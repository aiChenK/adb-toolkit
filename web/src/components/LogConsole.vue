<template>
  <section v-if="logs.length || running.size" class="panel">
    <header>
      <strong>执行日志 · {{ logs.length }}</strong>
      <button class="link" :aria-expanded="open" @click="open = !open">{{ open ? '折叠' : '展开' }}</button>
      <button class="link end" :disabled="!logs.length" @click="clear">清空日志</button>
    </header>
    <div v-for="[key, job] in running" :key="key" class="meta pending">
      <span role="status">执行中</span>
      <strong>{{ job.target }} · {{ job.title }}</strong>
      <button class="link danger end" @click="$emit('cancel', key)">取消</button>
    </div>
    <template v-if="open && logs.length">
      <div class="filters">
        <select v-model="device" aria-label="按设备筛选">
          <option value="">全部设备</option>
          <option v-for="target in targets" :key="target">{{ target }}</option>
        </select>
        <input v-model.trim="keyword" type="search" aria-label="命令关键词" placeholder="命令、包名或参数" />
        <select v-model="status" aria-label="按结果筛选">
          <option value="">全部结果</option>
          <option>成功</option>
          <option>失败</option>
          <option>已取消</option>
          <option>结果未知</option>
        </select>
        <button class="link" @click="resetFilters">重置筛选</button>
      </div>
      <ol>
        <li v-if="!filtered.length">没有符合条件的记录</li>
        <li v-for="item in filtered" :key="item.id">
          <div class="meta">
            <span :class="{ failed: item.status !== '成功' }">{{ item.status }}</span>
            <time>{{ item.time }}</time>
            <small>{{ item.duration }} ms</small>
            <strong>{{ item.target }} · {{ item.title }}</strong>
            <div class="end">
              <button v-if="item.cmd" class="link" @click="$emit('refill', item)">回填命令</button>
              <button class="link" @click="copyText(item.data)">复制</button>
            </div>
          </div>
          <details v-if="item.data.length > 500 || item.data.split('\n', 7).length > 6">
            <summary>{{ item.data.slice(0, 90).split('\n')[0] }}… · 展开或折叠输出</summary>
            <pre>{{ item.data }}</pre>
          </details>
          <pre v-else>{{ item.data }}</pre>
        </li>
      </ol>
    </template>
  </section>
</template>

<script>
import { message } from '@/utils/message';

export default {
  name: 'LogConsole',
  props: {
    logs: { type: Array, default: () => [] },
    running: { type: Map, required: true }
  },
  emits: ['clear-logs', 'cancel', 'refill'],
  data() {
    return { open: true, device: '', keyword: '', status: '' };
  },
  computed: {
    targets() {
      return [...new Set(this.logs.map(item => item.target))];
    },
    filtered() {
      const keyword = this.keyword.toLowerCase();
      return this.logs.filter(item =>
        (!this.device || item.target === this.device) &&
        (!this.status || item.status === this.status) &&
        item.title.toLowerCase().includes(keyword)
      );
    }
  },
  methods: {
    resetFilters() {
      this.device = this.keyword = this.status = '';
    },
    clear() {
      this.resetFilters();
      this.$emit('clear-logs');
    },
    async copyText(text) {
      try {
        await navigator.clipboard.writeText(text);
        message.success('已复制到剪贴板');
      } catch {
        message.error('复制失败，请手动选取复制');
      }
    }
  }
};
</script>

<style scoped>
header, .meta, .filters {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
header { padding: 12px 18px; }
.pending, .filters { padding: 0 18px 10px; }
.filters select { width: auto; max-width: 100%; }
.filters input { flex: 1 1 200px; }
.end { margin-left: auto; }
ol { list-style: none; max-height: 440px; overflow: auto; margin: 0; padding: 0 18px; }
li { border-top: 1px solid var(--border); padding: 10px 0; }
.meta { font-size: 13px; }
.meta span { flex-shrink: 0; color: #10704a; }
.meta.pending span { color: var(--primary); }
.meta .failed { color: var(--danger); }
time, small { color: var(--muted); font: 12px monospace; }
strong { overflow-wrap: anywhere; }
.meta strong { flex: 1 1 220px; }
summary { cursor: pointer; font-size: 13px; color: var(--muted); margin-top: 6px; overflow-wrap: anywhere; }
pre {
  margin: 6px 0 0;
  padding: 10px;
  border-radius: 6px;
  background: #f5f7fa;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  font: 13px/1.5 "SFMono-Regular", Consolas, monospace;
  max-height: 280px;
  overflow: auto;
}
@media (max-width: 540px) {
  .meta { gap: 4px 10px; }
  .meta strong { order: 1; flex-basis: 100%; }
  .filters input { order: 1; }
}
</style>
