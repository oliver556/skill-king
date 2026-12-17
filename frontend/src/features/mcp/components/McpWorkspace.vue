<script setup lang="ts">
import { useQuery, useQueryClient } from "@tanstack/vue-query";
import { computed, reactive, shallowRef } from "vue";

import AppDialog from "@/components/app/AppDialog.vue";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

import { deleteMCPServer, fixMCPServer, listMCPServers, upsertMCPServer, type MCPServerItem } from "../api";

const HARNESS_IDS = ["codex", "antigravity", "claude", "cursor", "opencode"] as const;

const queryClient = useQueryClient();
const query = useQuery({ queryKey: ["mcp", "servers"], queryFn: listMCPServers });

const filter = shallowRef<"all" | "healthy" | "issues">("all");
const busy = shallowRef(false);
const notice = shallowRef("");
const errorMessage = shallowRef("");

function formatError(err: unknown, fallback: string): string {
  if (err instanceof Error && err.message.trim()) return err.message;
  if (typeof err === "string" && err.trim()) return err;
  return fallback;
}

const servers = computed(() => query.data.value?.servers ?? []);
const summary = computed(() => query.data.value?.summary ?? { total: 0, healthy: 0, issues: 0 });
const filtered = computed(() => {
  if (filter.value === "healthy") return servers.value.filter((s) => s.health === "healthy");
  if (filter.value === "issues") return servers.value.filter((s) => s.health !== "healthy");
  return servers.value;
});

function flash(msg: string) {
  notice.value = msg;
  window.setTimeout(() => {
    if (notice.value === msg) notice.value = "";
  }, 3000);
}

function transportTooltip(transport: string): string {
  const t = transport.toLowerCase();
  if (t === "stdio") return "本地子进程通信";
  if (t === "http" || t === "sse" || t === "streamable_http") return "远程网络通信";
  return transport;
}

async function refresh() {
  await queryClient.invalidateQueries({ queryKey: ["mcp", "servers"] });
}

// --- Fix Diff Modal ---
const fixOpen = shallowRef(false);
const activeServer = shallowRef<MCPServerItem | null>(null);
const pendingDelete = shallowRef<MCPServerItem | null>(null);

async function confirmDeleteMCP(skipBackup: boolean) {
  const srv = pendingDelete.value;
  if (!srv) return;
  busy.value = true;
  errorMessage.value = "";
  try {
    await deleteMCPServer(srv.id, skipBackup);
    pendingDelete.value = null;
    fixOpen.value = false;
    await refresh();
    flash(skipBackup ? `已直接删除 MCP「${srv.name}」` : `已备份并删除 MCP「${srv.name}」`);
  } catch (err) {
    pendingDelete.value = null;
    errorMessage.value = formatError(err, `删除 MCP「${srv.name}」失败`);
  } finally {
    busy.value = false;
  }
}

function openFixModal(server: MCPServerItem) {
  errorMessage.value = "";
  activeServer.value = server;
  fixOpen.value = true;
}

async function applyFix() {
  const srv = activeServer.value;
  if (!srv || srv.issues.length === 0) return;
  busy.value = true;
  errorMessage.value = "";
  try {
    await fixMCPServer(srv.id, srv.issues[0].harness);
    fixOpen.value = false;
    await refresh();
    flash(`已备份并修复 ${srv.name} 的失效路径`);
  } catch (err) {
    fixOpen.value = false;
    errorMessage.value = formatError(err, `修复 MCP「${srv.name}」失败`);
  } finally {
    busy.value = false;
  }
}

// --- Create MCP Modal ---
const createOpen = shallowRef(false);
const createForm = reactive({
  name: "",
  transport: "stdio" as "stdio" | "http",
  command: "",
  argsText: "",
  url: "",
  targets: { codex: true, antigravity: true, claude: true, cursor: true, opencode: true } as Record<string, boolean>,
});

function openCreateModal() {
  errorMessage.value = "";
  createOpen.value = true;
}

async function submitCreate() {
  if (!createForm.name.trim()) return;
  busy.value = true;
  errorMessage.value = "";
  try {
    await upsertMCPServer({
      name: createForm.name.trim(),
      transport: createForm.transport,
      command: createForm.command.trim(),
      args: createForm.argsText.trim() ? createForm.argsText.trim().split(/\s+/) : [],
      url: createForm.url.trim(),
      env: {},
      targets: { ...createForm.targets },
    });
    createOpen.value = false;
    createForm.name = "";
    createForm.command = "";
    createForm.argsText = "";
    createForm.url = "";
    await refresh();
    flash("已写入 MCP 配置并自动备份原文件");
  } catch (err) {
    errorMessage.value = formatError(err, "保存 MCP 配置失败");
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <div class="grid w-full min-w-0 grid-cols-[minmax(0,1fr)] gap-5">
    <div class="grid grid-cols-[minmax(0,1fr)_auto] items-end gap-4 max-[680px]:grid-cols-1">
      <div>
        <h1 class="text-2xl font-[760] tracking-[-.03em] text-[var(--ink)]">MCP 服务器</h1>
        <p class="mt-1.5 text-sm text-[var(--muted)]">跨 Codex / Antigravity / Claude / Cursor / OpenCode 统一扫描 MCP 配置，敏感 Env 默认脱敏并检测失效路径。</p>
      </div>
      <div class="flex items-center gap-2">
        <Button @click="refresh">健康检查</Button>
        <Button variant="primary" @click="openCreateModal">+ 新增 MCP</Button>
      </div>
    </div>

    <div v-if="notice" class="rounded-[var(--radius-md)] border border-[var(--accent-line)] bg-[var(--accent-soft)] px-4 py-2.5 text-sm text-[var(--ink)]">
      {{ notice }}
    </div>

    <div
      v-if="errorMessage && !createOpen"
      role="alert"
      class="flex items-center justify-between gap-3 rounded-[var(--radius-md)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-4 py-2.5 text-sm text-[var(--destructive)]"
    >
      <span>{{ errorMessage }}</span>
      <button type="button" class="shrink-0 cursor-pointer text-xs underline opacity-80 hover:opacity-100" @click="errorMessage = ''">关闭</button>
    </div>

    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-2">
        <Badge variant="success">{{ summary.healthy }} 个健康</Badge>
        <Badge v-if="summary.issues > 0" variant="warning">⚠ {{ summary.issues }} 个需修复</Badge>
        <Badge variant="default">敏感 Env / Token 默认脱敏</Badge>
      </div>
      <div class="inline-flex items-center rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-1">
        <Button size="sm" variant="ghost" :class="filter === 'all' ? 'bg-[var(--panel-3)] text-[var(--ink)]' : 'text-[var(--muted)]'" @click="filter = 'all'">全部 ({{ summary.total }})</Button>
        <Button size="sm" variant="ghost" :class="filter === 'healthy' ? 'bg-[var(--panel-3)] text-[var(--ink)]' : 'text-[var(--muted)]'" @click="filter = 'healthy'">健康</Button>
        <Button size="sm" variant="ghost" :class="filter === 'issues' ? 'bg-[var(--panel-3)] text-[var(--ink)]' : 'text-[var(--muted)]'" @click="filter = 'issues'">需修复</Button>
      </div>
    </div>

    <section class="min-w-0 overflow-hidden rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)]">
      <div v-if="query.isPending.value" class="p-8 text-center text-sm text-[var(--muted)]">正在扫描各客户端 MCP 配置…</div>
      <div v-else-if="filtered.length === 0" class="p-8 text-center text-sm text-[var(--muted)]">暂无匹配的 MCP 服务器</div>
      <div v-else class="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-1.5 p-2.5">
        <article
          v-for="srv in filtered"
          :key="srv.id"
          class="flex min-w-0 items-center gap-3.5 rounded-[var(--radius-sm)] px-3.5 py-3 transition-colors hover:bg-[var(--panel-2)] max-[680px]:flex-wrap"
        >
          <div
            class="grid size-9 shrink-0 place-items-center rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] font-[var(--font-mono)] text-[11px] font-bold"
            :class="srv.health === 'healthy' ? 'text-[var(--accent)]' : 'text-[var(--warning)]'"
          >
            MCP
          </div>
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-2">
              <strong class="text-sm text-[var(--ink)]">{{ srv.name }}</strong>
              <Badge :variant="srv.health === 'healthy' ? 'success' : 'warning'">{{ srv.health === "healthy" ? "健康" : "⚠ 路径失效" }}</Badge>
              <span v-if="srv.sourceLabel" class="group/tip relative inline-flex">
                <Badge
                  :variant="srv.sourceType === 'npx_cache' ? 'warning' : srv.sourceType === 'external_app' ? 'warning' : 'default'"
                >
                  {{ srv.sourceLabel }}
                </Badge>
                <span
                  v-if="srv.sourceDetail"
                  class="pointer-events-none absolute top-full left-1/2 z-30 mt-1.5 -translate-x-1/2 whitespace-nowrap rounded-md border border-[var(--border-strong)] bg-[var(--panel-3)] px-2.5 py-1 text-[11px] font-normal text-[var(--ink)] opacity-0 shadow-lg transition-opacity duration-100 group-hover/tip:opacity-100"
                >
                  {{ srv.sourceDetail }}
                </span>
              </span>
              <span class="group/tip relative inline-flex">
                <Badge variant="default">{{ srv.transport }}</Badge>
                <span
                  class="pointer-events-none absolute top-full left-1/2 z-30 mt-1.5 -translate-x-1/2 whitespace-nowrap rounded-md border border-[var(--border-strong)] bg-[var(--panel-3)] px-2.5 py-1 text-[11px] font-normal text-[var(--ink)] opacity-0 shadow-lg transition-opacity duration-100 group-hover/tip:opacity-100"
                >
                  {{ transportTooltip(srv.transport) }}
                </span>
              </span>
              <Badge v-if="srv.maskedEnv" variant="default">ENV 已脱敏</Badge>
            </div>
            <div class="mt-1 truncate font-[var(--font-mono)] text-xs text-[var(--muted)]">
              {{ srv.command ? `${srv.command} ${(srv.args ?? []).join(' ')}` : srv.url || srv.healthNote }}
            </div>
            <div v-if="srv.issues.length > 0" class="mt-1 text-xs text-[var(--warning)]">{{ srv.issues[0].reason }}</div>
            <div class="mt-2 flex flex-wrap gap-1.5">
              <span
                v-for="hid in HARNESS_IDS"
                :key="hid"
                class="rounded border px-2 py-0.5 font-[var(--font-mono)] text-[11px]"
                :class="srv.bindings?.[hid] ? 'border-[var(--accent-line)] bg-[var(--accent-soft)] text-[var(--accent)]' : 'border-[var(--border)] bg-[var(--panel-2)] text-[var(--subtle)] opacity-55'"
              >
                {{ hid }}
              </span>
            </div>
          </div>
          <div class="flex shrink-0 items-center gap-2">
            <Button v-if="srv.issues.length > 0" size="sm" variant="primary" @click="openFixModal(srv)">一键修复 Diff…</Button>
            <Button v-else size="sm" @click="openFixModal(srv)">查看配置</Button>
            <Button size="sm" variant="destructive" @click="pendingDelete = srv">删除</Button>
          </div>
        </article>
      </div>
    </section>

    <!-- MCP Config / Fix Diff Dialog -->
    <AppDialog
      :open="fixOpen"
      :title="`${activeServer?.issues.length ? 'MCP 失效路径修复 Diff' : 'MCP 配置详情'} · ${activeServer?.name ?? ''}`"
      size="lg"
      @update:open="fixOpen = $event"
    >
      <div v-if="activeServer" class="grid gap-3">
        <div v-if="activeServer.sourceLabel || activeServer.sourceDetail" class="rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--panel-2)] px-3 py-2 text-xs text-[var(--muted)]">
          <span class="font-semibold text-[var(--ink)]">来源：{{ activeServer.sourceLabel }}</span>
          <span v-if="activeServer.sourceDetail"> · {{ activeServer.sourceDetail }}</span>
        </div>
        <div v-if="activeServer.issues.length > 0" class="rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--bg)] font-[var(--font-mono)] text-xs leading-6">
          <div class="border-b border-[var(--border)] bg-[var(--panel-2)] px-3 py-1.5 text-[11px] text-[var(--muted)]">
            {{ activeServer.issues[0].configPath }}
          </div>
          <div class="bg-red-500/15 px-3 py-1 text-red-200">- "command": "{{ activeServer.issues[0].currentCommand }}"</div>
          <div class="bg-emerald-500/15 px-3 py-1 text-emerald-200">+ "command": "{{ activeServer.issues[0].suggestedCommand || activeServer.name }}"</div>
        </div>
        <div v-else class="rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--bg)] p-3 font-[var(--font-mono)] text-xs text-[var(--muted)]">
          <div>transport: {{ activeServer.transport }}</div>
          <div v-if="activeServer.command">command: {{ activeServer.command }} {{ (activeServer.args ?? []).join(" ") }}</div>
          <div v-if="activeServer.url">url: {{ activeServer.url }}</div>
          <div v-if="activeServer.maskedEnv">env: {{ JSON.stringify(activeServer.maskedEnv) }}</div>
        </div>
        <div v-if="activeServer.configPaths && Object.keys(activeServer.configPaths).length > 0" class="rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--bg)] p-3 text-xs">
          <div class="mb-1.5 font-semibold text-[var(--muted)]">写入配置文件位置</div>
          <div v-for="(cfgPath, hid) in activeServer.configPaths" :key="hid" class="flex items-baseline gap-2 font-[var(--font-mono)] text-[11px] leading-5 text-[var(--muted)]">
            <span class="w-24 shrink-0 text-[var(--accent)]">{{ hid }}</span>
            <span class="truncate">{{ cfgPath }}</span>
          </div>
        </div>
      </div>
      <template #footer>
        <div class="flex w-full items-center justify-between gap-2">
          <Button v-if="activeServer" variant="destructive" @click="pendingDelete = activeServer">删除 MCP</Button>
          <div class="flex gap-2">
            <Button @click="fixOpen = false">关闭</Button>
            <Button v-if="activeServer && activeServer.issues.length > 0 && activeServer.issues[0].suggestedCommand" variant="primary" :loading="busy" @click="applyFix">备份并修复配置</Button>
          </div>
        </div>
      </template>
    </AppDialog>

    <!-- Delete MCP Confirm Dialog -->
    <AppDialog
      :open="pendingDelete !== null"
      :title="`确认删除 MCP「${pendingDelete?.name ?? ''}」？`"
      size="md"
      @update:open="pendingDelete = $event ? pendingDelete : null"
    >
      <p class="text-sm text-[var(--muted)]">
        将从所有已配置的客户端文件中移除该 MCP 服务器。如不需要留存副本，可直接删除以节省空间。
      </p>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <Button @click="pendingDelete = null">取消</Button>
          <Button variant="outline" :disabled="busy" @click="confirmDeleteMCP(false)">备份并删除</Button>
          <Button variant="destructive" :loading="busy" @click="confirmDeleteMCP(true)">直接删除（不备份）</Button>
        </div>
      </template>
    </AppDialog>

    <!-- Create MCP Dialog -->
    <AppDialog :open="createOpen" title="新增 MCP 服务器" size="lg" @update:open="createOpen = $event">
      <div class="grid gap-3">
        <div
          v-if="errorMessage"
          role="alert"
          class="rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-3 py-2 text-xs text-[var(--destructive)]"
        >
          {{ errorMessage }}
        </div>
        <label class="grid gap-1 text-xs text-[var(--muted)]">
          <span>服务名称</span>
          <Input v-model="createForm.name" placeholder="例如：codegraph" />
        </label>
        <label class="grid gap-1 text-xs text-[var(--muted)]">
          <span>执行命令 (command)</span>
          <Input v-model="createForm.command" placeholder="例如：codegraph" />
        </label>
        <label class="grid gap-1 text-xs text-[var(--muted)]">
          <span>参数 (空格分隔)</span>
          <Input v-model="createForm.argsText" placeholder="例如：serve --mcp" />
        </label>
      </div>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <Button @click="createOpen = false">取消</Button>
          <Button variant="primary" :loading="busy" @click="submitCreate">写入配置</Button>
        </div>
      </template>
    </AppDialog>
  </div>
</template>
