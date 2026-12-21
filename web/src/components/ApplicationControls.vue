<template>
  <div class="application">
    <div class="actions">
      <label class="field">
        <span>应用包名</span>
        <input v-model="item.commandForm.packageName" placeholder="例如 com.example.app"
          spellcheck="false" @keydown.enter.prevent="run('getAppInfo')" />
      </label>
      <button :disabled="blocked" @click="run('getPackage')">获取前台</button>
      <button :disabled="blocked" :aria-expanded="picking" @click="picking ? picking = false : loadPackages()">
        {{ picking ? '收起列表' : '选择应用' }}
      </button>
      <button :disabled="blocked || !packageName" @click="run('getAppInfo')">应用信息</button>
    </div>

    <div v-if="picking" class="picker">
      <div class="actions">
        <input ref="search" v-model.trim="query" type="search" aria-label="搜索包名" placeholder="搜索已安装的应用包名"
          @keydown.esc="picking = false" />
        <button class="link" :disabled="blocked" @click="loadPackages">刷新列表</button>
      </div>
      <div v-if="recent.length" class="recent">
        最近使用
        <button v-for="pkg in recent" :key="pkg" class="link" :disabled="blocked" @click="select(pkg)">{{ pkg }}</button>
      </div>
      <div class="packages">
        <button v-for="pkg in filtered" :key="pkg" :disabled="blocked" @click="select(pkg)">{{ pkg }}</button>
        <span v-if="!filtered.length">没有匹配的应用</span>
      </div>
    </div>

    <p v-if="info">
      版本 {{ info.versionName || '未知' }} · 版本代码 {{ info.versionCode }} · 安装路径 <code>{{ info.path }}</code>
    </p>
    <div class="actions operations">
      <button v-for="op in operations" :key="op" :disabled="blocked || !packageName"
        :class="{ danger: op === 'clear' }" @click="run(op)">{{ labels[op] }}</button>
    </div>
  </div>
</template>

<script>
import { OP_LABELS } from '@/constants/commands';
import { readList, savePreference } from '@/utils/storage';

const recentKey = 'adb_toolkit_recent_packages';

export default {
  props: {
    item: { type: Object, required: true },
    target: { type: String, required: true },
    online: Boolean,
    blocked: Boolean,
    execute: { type: Function, required: true }
  },
  data() {
    return {
      labels: OP_LABELS,
      operations: ['start', 'restart', 'stop', 'clearCache', 'clear'],
      picking: false, query: '', packages: [], recent: [], info: null, infoTimer: null
    };
  },
  computed: {
    packageName() {
      return this.item.commandForm.packageName.trim();
    },
    filtered() {
      const query = this.query.toLowerCase();
      return this.packages.filter(pkg => pkg.toLowerCase().includes(query));
    }
  },
  watch: {
    target() {
      this.picking = false;
      this.packages = [];
      this.recent = [];
      this.query = '';
      this.scheduleInfo();
    },
    packageName: 'scheduleInfo'
  },
  beforeUnmount() {
    clearTimeout(this.infoTimer);
  },
  methods: {
    scheduleInfo() {
      this.info = null;
      clearTimeout(this.infoTimer);
      // 输入期间不自动连接新地址，仅查询已在线的设备。
      if (!this.online || !this.packageName) return;
      this.infoTimer = setTimeout(() => {
        if (this.online) this.run('getAppInfo');
      }, 600);
    },
    async loadPackages() {
      const { target } = this;
      this.picking = false;
      const packages = await this.execute({ op: 'listPackages', target }, this.item);
      if (!packages || this.target !== target) return;
      this.packages = packages;
      this.recent = readList(recentKey).filter(pkg => packages.includes(pkg)).slice(0, 5);
      this.picking = true;
      await this.$nextTick();
      this.$refs.search?.focus();
    },
    select(pkg) {
      this.picking = false;
      this.query = '';
      this.item.commandForm.packageName = pkg;
      this.$nextTick(() => this.run('getAppInfo'));
    },
    async run(op) {
      const { target, packageName } = this;
      if (this.blocked || (!packageName && op !== 'getPackage')) return;
      clearTimeout(this.infoTimer);
      if (op === 'clear' && !window.confirm(
        `确定清除应用的全部数据？\n设备：${target}\n包名：${packageName}\n登录状态和本地数据将被删除，此操作无法撤销。`
      )) return;
      if (op === 'getAppInfo') this.info = null;
      const payload = { op, target };
      if (op !== 'getPackage') payload.packageName = packageName;
      const output = await this.execute(payload, this.item);
      if (output === undefined || target !== this.target || packageName !== this.packageName) return;
      if (op === 'getPackage') {
        this.select(output);
        return;
      }
      if (op === 'getAppInfo') this.info = output;
      const recent = readList(recentKey).filter(pkg => pkg !== packageName);
      savePreference(recentKey, JSON.stringify([packageName, ...recent].slice(0, 20)));
    }
  }
};
</script>

<style scoped>
.application { margin-top: 12px; padding-top: 14px; border-top: 1px solid var(--border); }
.actions { display: flex; align-items: end; flex-wrap: wrap; gap: 10px; }
.actions .field, .actions input { flex: 1 1 250px; }
.operations { margin-top: 12px; }
.picker { padding: 12px; background: #f4f6fa; border-radius: 6px; margin-top: 10px; }
.packages { display: grid; max-height: 200px; overflow: auto; margin-top: 8px; }
.packages button { text-align: left; border: none; border-radius: 0; font-family: monospace; }
.picker button { white-space: normal; overflow-wrap: anywhere; }
.recent, p { color: var(--muted); font-size: 13px; margin: 8px 0 0; overflow-wrap: anywhere; }
@media (max-width: 620px) {
  .actions .field { flex-basis: 100%; }
  .actions { gap: 6px; }
  .actions button { flex: 1; padding-inline: 6px; }
}
</style>
