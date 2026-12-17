<script setup lang="ts">
import { computed, reactive, shallowRef } from "vue";
import { useQuery, useQueryClient } from "@tanstack/vue-query";

import AppDialog from "@/components/app/AppDialog.vue";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";

import { deleteCommand, listCommands, saveCommand, type CommandItem } from "../api";

const CMD_HARNESSES = [
  { id: "codex", label: "codex" },
  { id: "claude", label: "claude" },
  { id: "cursor", label: "cursor" },
  { id: "opencode", label: "opencode" },
  { id: "antigravity", label: "antigravity" },
] as const;

const queryClient = useQueryClient();
const commandsQuery = useQuery({ queryKey: ["commands", "list"], queryFn: listCommands });

const search = shallowRef("");
const busy = shallowRef(false);
const notice = shallowRef("");
const errorMessage = shallowRef("");
const expanded = reactive<Record<string, boolean>>({});

function formatError(err: unknown, fallback: string): string {
  if (err instanceof Error && err.message.trim()) return err.message;
  if (typeof err === "string" && err.trim()) return err;
  return fallback;
}

const items = computed(() => commandsQuery.data.value?.items ?? []);
const summary = computed(() => commandsQuery.data.value?.summary ?? { total: 0, synced: 0, drifted: 0 });
const filtered = computed(() => {
  const q = search.value.trim().toLowerCase();
  if (!q) return items.value;
  return items.value.filter(
    (c) =>
      c.name.toLowerCase().includes(q) ||
      c.description.toLowerCase().includes(q) ||
      c.body.toLowerCase().includes(q),
  );
});

function flash(msg: string) {
  notice.value = msg;
  window.setTimeout(() => {
    if (notice.value === msg) notice.value = "";
  }, 3000);
}

async function reload() {
  await queryClient.invalidateQueries({ queryKey: ["commands", "list"] });
}

// Editor dialog
const editorOpen = shallowRef(false);
const editingExisting = shallowRef(false);
const draft = reactive({
  name: "",
  body: "",
  targets: { codex: true, claude: true, cursor: true, opencode: true, antigravity: false } as Record<string, boolean>,
});

function openEditor(cmd?: CommandItem) {
  errorMessage.value = "";
  editingExisting.value = !!cmd;
  draft.name = cmd?.name ?? "";
  draft.body = cmd?.body ?? "";
  draft.targets = cmd
    ? { ...cmd.targets }
    : { codex: true, claude: true, cursor: true, opencode: true, antigravity: false };
  editorOpen.value = true;
}

async function submitEditor() {
  if (!draft.name.trim() || !draft.body.trim()) return;
  busy.value = true;
  errorMessage.value = "";
  try {
    await saveCommand({ name: draft.name.trim(), body: draft.body, targets: { ...draft.targets } });
    editorOpen.value = false;
    await reload();
    flash(`已保存并同步命令 /${draft.name.trim()}（修改前已自动备份）`);
  } catch (err) {
    errorMessage.value = formatError(err, `保存命令 /${draft.name.trim()} 失败`);
  } finally {
    busy.value = false;
  }
}

async function toggleTarget(cmd: CommandItem, hid: string) {
  const next = { ...cmd.targets, [hid]: !cmd.targets?.[hid] };
  busy.value = true;
  errorMessage.value = "";
  try {
    await saveCommand({ name: cmd.name, body: cmd.body, targets: next });
    await reload();
    flash(`已更新 /${cmd.name} 在 ${hid} 的分发状态`);
  } catch (err) {
    errorMessage.value = formatError(err, `更新 /${cmd.name} 在 ${hid} 的分发状态失败`);
  } finally {
    busy.value = false;
  }
}

const pendingDelete = shallowRef<CommandItem | null>(null);
async function confirmDelete(skipBackup = true) {
  if (!pendingDelete.value) return;
  const name = pendingDelete.value.name;
  busy.value = true;
  errorMessage.value = "";
  try {
    await deleteCommand(name, skipBackup);
    pendingDelete.value = null;
    await reload();
    flash(skipBackup ? `已直接从所有客户端删除 /${name}` : `已备份并从所有客户端删除 /${name}`);
  } catch (err) {
    pendingDelete.value = null;
    errorMessage.value = formatError(err, `删除命令 /${name} 失败`);
  } finally {
    busy.value = false;
  }
}

function lineCount(body: string): number {
  return (body || "").split("\n").length;
}
</script>

<template>
  <div class="mx-auto grid w-full min-w-0 grid-cols-[minmax(0,1fr)] gap-5">
    <section class="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-4 rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] px-5 py-4 max-[760px]:grid-cols-1">
      <div>
        <div class="font-[var(--font-mono)] text-[11px] font-bold tracking-[0.08em] text-[var(--accent)]">SLASH COMMANDS</div>
        <h1 class="mt-1 text-2xl font-[760] tracking-[-.03em] text-[var(--ink)]">自定义斜杠命令</h1>
        <p class="mt-1.5 text-sm text-[var(--muted)]">
          统一管理跨客户端自定义 Prompt 快捷命令（Cursor / OpenCode / Claude / Codex / Antigravity），一键跨端同步与自动备份。
        </p>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <Button :loading="commandsQuery.isFetching.value" @click="reload">刷新扫描</Button>
        <Button variant="primary" @click="openEditor()">+ 新建斜杠命令</Button>
      </div>
    </section>

    <div v-if="notice" class="rounded-[var(--radius-md)] border border-[var(--accent-line)] bg-[var(--accent-soft)] px-4 py-2.5 text-xs font-medium text-[var(--ink)]">
      {{ notice }}
    </div>

    <div
      v-if="errorMessage && !editorOpen"
      role="alert"
      class="flex items-center justify-between gap-3 rounded-[var(--radius-md)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-4 py-2.5 text-xs font-medium text-[var(--destructive)]"
    >
      <span>{{ errorMessage }}</span>
      <button type="button" class="shrink-0 cursor-pointer underline opacity-80 hover:opacity-100" @click="errorMessage = ''">关闭</button>
    </div>

    <div class="flex flex-wrap items-center justify-between gap-3">
      <Input v-model="search" placeholder="搜索命令名或内容…" class="max-w-xs" />
      <div class="flex items-center gap-2 text-xs text-[var(--muted)]">
        <Badge variant="default">共 {{ summary.total }} 个命令</Badge>
        <Badge variant="success">{{ summary.synced }} 个多端一致</Badge>
        <Badge v-if="summary.drifted > 0" variant="warning">{{ summary.drifted }} 个存在多端差异</Badge>
      </div>
    </div>

    <section v-if="filtered.length === 0" class="rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-10 text-center">
      <div class="text-sm font-semibold text-[var(--ink)]">暂无自定义斜杠命令</div>
      <p class="mt-1.5 text-xs text-[var(--muted)]">点击右上角「+ 新建斜杠命令」创建并分发到多个 AI 客户端。</p>
    </section>

    <section v-else class="grid gap-3">
      <article
        v-for="cmd in filtered"
        :key="cmd.name"
        class="rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-4"
      >
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-2">
              <strong class="font-[var(--font-mono)] text-sm text-[var(--ink)]">{{ cmd.slash }}</strong>
              <Badge :variant="cmd.inSync ? 'success' : 'warning'">{{ cmd.inSync ? "多端一致" : "多端内容存在差异" }}</Badge>
            </div>
            <p class="mt-1 text-xs text-[var(--muted)]">{{ cmd.description }}</p>
          </div>
          <div class="flex items-center gap-1.5">
            <Button v-if="!cmd.inSync" size="sm" variant="primary" :disabled="busy" @click="openEditor(cmd)">统一同步</Button>
            <Button size="sm" @click="openEditor(cmd)">编辑</Button>
            <Button size="sm" variant="destructive" @click="pendingDelete = cmd">删除</Button>
          </div>
        </div>

        <div class="mt-3 overflow-hidden rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--bg)]">
          <pre
            class="overflow-auto p-3 font-[var(--font-mono)] text-xs leading-6 whitespace-pre-wrap text-[var(--muted)]"
            :class="expanded[cmd.name] ? 'max-h-none' : 'max-h-40'"
          >{{ cmd.body }}</pre>
          <button
            v-if="lineCount(cmd.body) > 6"
            type="button"
            class="flex w-full cursor-pointer items-center justify-center border-t border-[var(--border)] bg-[var(--panel-2)]/70 py-1.5 text-[11px] font-medium text-[var(--muted)] hover:bg-[var(--panel-2)] hover:text-[var(--ink)]"
            @click="expanded[cmd.name] = !expanded[cmd.name]"
          >
            {{ expanded[cmd.name] ? "收起内容 ↑" : `展开全部（共 ${lineCount(cmd.body)} 行）↓` }}
          </button>
        </div>

        <div class="mt-3 flex flex-wrap items-center gap-1.5">
          <span class="mr-1 text-xs text-[var(--subtle)]">生效客户端（点击切换）：</span>
          <button
            v-for="h in CMD_HARNESSES"
            :key="h.id"
            type="button"
            class="cursor-pointer rounded border px-2 py-0.5 font-[var(--font-mono)] text-[11px] font-semibold transition-colors"
            :class="cmd.targets?.[h.id] ? 'border-[var(--accent-line)] bg-[var(--accent-soft)] text-[var(--accent)]' : 'border-[var(--border)] bg-[var(--panel-2)] text-[var(--subtle)]'"
            :disabled="busy"
            @click="toggleTarget(cmd, h.id)"
          >
            {{ h.label }}
          </button>
        </div>
      </article>
    </section>

    <!-- Create / Edit Dialog -->
    <AppDialog :open="editorOpen" :title="editingExisting ? `编辑命令 /${draft.name}` : '新建斜杠命令'" size="lg" @update:open="editorOpen = $event">
      <div class="grid gap-3">
        <div
          v-if="errorMessage"
          role="alert"
          class="rounded-[var(--radius-sm)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-3 py-2 text-xs text-[var(--destructive)]"
        >
          {{ errorMessage }}
        </div>
        <label class="grid gap-1 text-xs text-[var(--muted)]">
          <span>命令名（不含斜杠，例如 xhs-title）</span>
          <Input v-model="draft.name" :disabled="editingExisting" placeholder="例如：xhs-title" />
        </label>
        <div class="grid gap-1 text-xs text-[var(--muted)]">
          <span>分发客户端</span>
          <div class="flex flex-wrap gap-1.5">
            <button
              v-for="h in CMD_HARNESSES"
              :key="h.id"
              type="button"
              class="cursor-pointer rounded border px-2.5 py-1 font-[var(--font-mono)] text-xs font-semibold"
              :class="draft.targets[h.id] ? 'border-[var(--accent-line)] bg-[var(--accent-soft)] text-[var(--accent)]' : 'border-[var(--border)] bg-[var(--panel-2)] text-[var(--subtle)]'"
              @click="draft.targets[h.id] = !draft.targets[h.id]"
            >
              {{ h.label }}
            </button>
          </div>
        </div>
        <label class="grid gap-1 text-xs text-[var(--muted)]">
          <span>Markdown 模板正文</span>
          <Textarea v-model="draft.body" rows="10" class="font-[var(--font-mono)] text-xs" placeholder="# 命令标题&#10;&#10;请输入 Prompt 模板内容…" />
        </label>
      </div>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <Button @click="editorOpen = false">取消</Button>
          <Button variant="primary" :loading="busy" :disabled="!draft.name.trim() || !draft.body.trim()" @click="submitEditor">备份并同步保存</Button>
        </div>
      </template>
    </AppDialog>

    <!-- Confirm Delete Dialog -->
    <AppDialog :open="pendingDelete !== null" :title="`确认删除 /${pendingDelete?.name ?? ''}`" size="md" @update:open="pendingDelete = $event ? pendingDelete : null">
      <p class="text-sm text-[var(--muted)]">
        将从所有客户端删除 <strong class="font-[var(--font-mono)] text-[var(--ink)]">{{ pendingDelete?.slash }}</strong>。如不需要留存副本，可直接删除以节省空间。
      </p>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <Button @click="pendingDelete = null">取消</Button>
          <Button variant="outline" :disabled="busy" @click="confirmDelete(false)">备份并删除</Button>
          <Button variant="destructive" :loading="busy" @click="confirmDelete(true)">直接删除（不备份）</Button>
        </div>
      </template>
    </AppDialog>
  </div>
</template>
