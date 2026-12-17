<script setup lang="ts">
import { computed, shallowRef } from "vue";
import { useQuery, useQueryClient } from "@tanstack/vue-query";

import AppDialog from "@/components/app/AppDialog.vue";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

import { cleanHooks, listHooks, type HookItem } from "../api";

const queryClient = useQueryClient();
const hooksQuery = useQuery({ queryKey: ["hooks", "list"], queryFn: listHooks });

const filter = shallowRef<"all" | "zombie" | "healthy">("all");
const busy = shallowRef(false);
const notice = shallowRef("");
const errorMessage = shallowRef("");
const confirmTarget = shallowRef<HookItem | "all_zombies" | null>(null);

function formatError(err: unknown, fallback: string): string {
  if (err instanceof Error && err.message.trim()) return err.message;
  if (typeof err === "string" && err.trim()) return err;
  return fallback;
}

const items = computed(() => hooksQuery.data.value?.items ?? []);
const summary = computed(() => hooksQuery.data.value?.summary ?? { total: 0, healthy: 0, zombie: 0, disabled: 0 });
const filtered = computed(() => {
  if (filter.value === "zombie") return items.value.filter((i) => i.status === "zombie");
  if (filter.value === "healthy") return items.value.filter((i) => i.status !== "zombie");
  return items.value;
});

function flash(msg: string) {
  notice.value = msg;
  window.setTimeout(() => {
    if (notice.value === msg) notice.value = "";
  }, 3500);
}

async function reload() {
  await queryClient.invalidateQueries({ queryKey: ["hooks", "list"] });
}

async function executeClean(backup: boolean) {
  if (!confirmTarget.value) return;
  busy.value = true;
  errorMessage.value = "";
  try {
    const ids = confirmTarget.value === "all_zombies" ? [] : [confirmTarget.value.id];
    const res = await cleanHooks(ids, backup);
    confirmTarget.value = null;
    await reload();
    flash(backup ? `已备份并清理 ${res.cleanedIds.length} 处 Hook 配置` : `已直接清理 ${res.cleanedIds.length} 处 Hook 配置`);
  } catch (err) {
    confirmTarget.value = null;
    errorMessage.value = formatError(err, "清理 Hook 失败");
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <div class="mx-auto grid w-full min-w-0 grid-cols-[minmax(0,1fr)] gap-5">
    <section class="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-4 rounded-[var(--radius-lg)] border border-[var(--border)] bg-[var(--panel)] px-5 py-4 max-[760px]:grid-cols-1">
      <div>
        <div class="font-[var(--font-mono)] text-[11px] font-bold tracking-[0.08em] text-[var(--accent)]">HOOKS</div>
        <h1 class="mt-1 text-2xl font-[760] tracking-[-.03em] text-[var(--ink)]">生命周期 Hooks</h1>
        <p class="mt-1.5 text-sm text-[var(--muted)]">
          自动盘点 Claude / Cursor / Gemini / Antigravity 及插件注册的 Hooks，识别脚本失效的僵尸 Hook 并一键备份清理。
        </p>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <Button :loading="hooksQuery.isFetching.value" @click="reload">重新扫描</Button>
        <Button
          v-if="summary.zombie > 0"
          variant="destructive"
          :disabled="busy"
          @click="confirmTarget = 'all_zombies'"
        >
          一键清理僵尸 Hook ({{ summary.zombie }})
        </Button>
      </div>
    </section>

    <div v-if="notice" class="rounded-[var(--radius-md)] border border-[var(--accent-line)] bg-[var(--accent-soft)] px-4 py-2.5 text-xs font-medium text-[var(--ink)]">
      {{ notice }}
    </div>

    <div
      v-if="errorMessage"
      role="alert"
      class="flex items-center justify-between gap-3 rounded-[var(--radius-md)] border border-[var(--destructive-line)] bg-[var(--destructive-soft)] px-4 py-2.5 text-xs font-medium text-[var(--destructive)]"
    >
      <span>{{ errorMessage }}</span>
      <button type="button" class="shrink-0 cursor-pointer underline opacity-80 hover:opacity-100" @click="errorMessage = ''">关闭</button>
    </div>

    <!-- Filter Bar & Summary -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="inline-flex items-center rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-1">
        <Button size="sm" variant="ghost" :class="filter === 'all' ? 'bg-[var(--panel-3)] text-[var(--ink)]' : 'text-[var(--muted)]'" @click="filter = 'all'">全部 ({{ summary.total }})</Button>
        <Button size="sm" variant="ghost" :class="filter === 'zombie' ? 'bg-[var(--panel-3)] text-[var(--ink)]' : 'text-[var(--muted)]'" @click="filter = 'zombie'">僵尸 Hook ({{ summary.zombie }})</Button>
        <Button size="sm" variant="ghost" :class="filter === 'healthy' ? 'bg-[var(--panel-3)] text-[var(--ink)]' : 'text-[var(--muted)]'" @click="filter = 'healthy'">正常 / 插件 ({{ summary.healthy + summary.disabled }})</Button>
      </div>
      <div class="flex flex-wrap items-center gap-2 text-xs text-[var(--muted)]">
        <Badge variant="success">{{ summary.healthy }} 个健康</Badge>
        <Badge v-if="summary.zombie > 0" variant="destructive">⚠ {{ summary.zombie }} 个僵尸 Hook</Badge>
        <Badge v-if="summary.disabled > 0" variant="default">{{ summary.disabled }} 个已禁用</Badge>
      </div>
    </div>

    <!-- Hooks List -->
    <section v-if="filtered.length === 0" class="rounded-[var(--radius-md)] border border-[var(--border)] bg-[var(--panel)] p-10 text-center">
      <div class="text-sm font-semibold text-[var(--ink)]">没有匹配的 Hook 记录</div>
      <p class="mt-1.5 text-xs text-[var(--muted)]">当前所有客户端配置中均未发现异常或匹配的 Hook。</p>
    </section>

    <section v-else class="grid gap-3">
      <article
        v-for="item in filtered"
        :key="item.id"
        class="rounded-[var(--radius-md)] border bg-[var(--panel)] p-4"
        :class="item.status === 'zombie' ? 'border-red-500/40' : 'border-[var(--border)]'"
      >
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div class="min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-2">
              <strong class="text-sm text-[var(--ink)]">{{ item.harnessLabel }} · {{ item.group }}</strong>
              <Badge :variant="item.status === 'zombie' ? 'destructive' : item.status === 'disabled' ? 'default' : 'success'">
                {{ item.status === "zombie" ? "僵尸 Hook" : item.status === "disabled" ? "已禁用" : "健康" }}
              </Badge>
              <Badge variant="default">{{ item.source }}</Badge>
            </div>
            <div class="mt-1 truncate font-[var(--font-mono)] text-xs text-[var(--muted)]">{{ item.configPath }}</div>
            <p v-if="item.reason" class="mt-1.5 text-xs text-red-300">{{ item.reason }}</p>
          </div>
          <div class="flex items-center gap-2">
            <Button
              v-if="item.removable"
              size="sm"
              :variant="item.status === 'zombie' ? 'destructive' : 'outline'"
              :disabled="busy"
              @click="confirmTarget = item"
            >
              {{ item.status === "zombie" ? "清理僵尸 Hook" : "移除 Hook" }}
            </Button>
            <Badge v-else variant="default">随插件托管</Badge>
          </div>
        </div>

        <div class="mt-3 flex flex-wrap items-center gap-1.5">
          <span class="text-xs text-[var(--subtle)]">监听事件 ({{ item.events.length }})：</span>
          <span
            v-for="ev in item.events"
            :key="ev"
            class="rounded border border-[var(--border)] bg-[var(--panel-2)] px-2 py-0.5 font-[var(--font-mono)] text-[11px] text-[var(--muted)]"
          >
            {{ ev }}
          </span>
        </div>

        <pre class="mt-3 max-h-24 overflow-auto rounded-[var(--radius-sm)] border border-[var(--border)] bg-[var(--bg)] p-2.5 font-[var(--font-mono)] text-[11px] leading-5 whitespace-pre-wrap text-[var(--muted)]">{{ item.command }}</pre>
      </article>
    </section>

    <!-- Confirm Clean Dialog -->
    <AppDialog
      :open="confirmTarget !== null"
      :title="confirmTarget === 'all_zombies' ? '一键清理全部僵尸 Hook' : '确认移除 Hook'"
      size="md"
      @update:open="confirmTarget = $event ? confirmTarget : null"
    >
      <div class="grid gap-2 text-sm text-[var(--muted)]">
        <p v-if="confirmTarget === 'all_zombies'">
          将精准移除全部 <strong class="text-red-300">{{ summary.zombie }}</strong> 处僵尸 Hook（不会改动 env、mcpServers 等其它配置）。你可以选择直接清理，或在清理前先备份原配置文件。
        </p>
        <p v-else-if="confirmTarget">
          将从 <code class="font-[var(--font-mono)] text-[var(--ink)]">{{ confirmTarget.configPath }}</code> 移除 <strong>{{ confirmTarget.harnessLabel }} · {{ confirmTarget.group }}</strong> 的 {{ confirmTarget.events.length }} 个事件钩子。
        </p>
      </div>
      <template #footer>
        <div class="flex w-full justify-end gap-2">
          <Button @click="confirmTarget = null">取消</Button>
          <Button variant="outline" :loading="busy" @click="executeClean(true)">备份并清理</Button>
          <Button variant="destructive" :loading="busy" @click="executeClean(false)">直接清理</Button>
        </div>
      </template>
    </AppDialog>
  </div>
</template>
