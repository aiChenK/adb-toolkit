<template>
  <header class="toolbar">
    <h1><span aria-hidden="true">&gt;_</span> ADB Toolkit</h1>
    <button @click="$emit('fill-ip')">填充本机代理 IP</button>
    <button @click="$emit('reset-groups')">重置设备组</button>
    <button class="primary" @click="$emit('add-item')">＋ 新增设备组</button>
  </header>

  <form class="panel command" @submit.prevent="handleExec">
    <label class="field">
      <span>快捷命令</span>
      <select @change="onPresetSelect($event.target)">
        <option value="" disabled selected>选择预置或收藏</option>
        <optgroup v-if="favorites.length" label="我的收藏">
          <option v-for="cmd in favorites" :key="cmd" :value="cmd">{{ cmd }}</option>
        </optgroup>
        <optgroup label="预置命令">
          <option v-for="option in commandOptions" :key="option.value" :value="option.value">
            {{ option.label }}
          </option>
        </optgroup>
      </select>
    </label>

    <label class="field command-target">
      <span>执行目标</span>
      <select :value="target" :title="execTooltip" @change="$emit('update:target', $event.target.value)">
        <option v-if="target === 'missing'" value="missing" disabled>请重新选择目标</option>
        <option value="">默认目标</option>
        <optgroup v-if="onlineDevices.length" label="已连接设备">
          <option v-for="dev in onlineDevices" :key="dev.id" :value="'dev:' + dev.id"
            :disabled="dev.status !== 'device'">
            {{ dev.model }} {{ dev.id }} ({{ dev.status === 'device' ? connectionType(dev) : dev.status }})
          </option>
        </optgroup>
        <optgroup label="配置设备组">
          <option v-for="group in items" :key="group.id"
            :value="'item:' + group.id" :disabled="!deviceAddress(group.commandForm)">
            {{ group.title }} ({{ deviceAddress(group.commandForm) || '未配置设备' }})
          </option>
        </optgroup>
      </select>
    </label>

    <label class="field command-text">
      <span>ADB 命令 · ↑ ↓ 查看本次历史</span>
      <input ref="command" v-model="freeCommandText" type="search" spellcheck="false" autocomplete="off"
        placeholder="例如 devices 或 shell wm size" @input="historyIndex = -1"
        @keydown.up.prevent="browseHistory(1)" @keydown.down.prevent="browseHistory(-1)" />
    </label>
    <button type="button" :disabled="!cmd" :aria-pressed="favorite" @click="toggleFavorite">
      {{ favorite ? '取消收藏' : '收藏' }}
    </button>
    <button class="primary" type="submit" :title="execTooltip" :disabled="busy || invalidTarget || !!blocked">
      {{ busy ? '执行中…' : '执行' }}
    </button>
    <div v-if="refillTarget" class="review" role="status">
      日志原目标 <strong>{{ refillTarget }}</strong> · 当前目标
      <strong>{{ invalidTarget ? '待选择' : executionTarget || 'ADB 默认' }}</strong>，请核对命令和目标后再执行。
      <button type="button" class="link" @click="refillTarget = ''">关闭提示</button>
    </div>
    <div v-if="blocked" class="review">{{ blocked }}</div>
  </form>
</template>

<script>
import { message } from '@/utils/message';
import { COMMAND_OPTIONS } from '@/constants/commands';
import { connectionType, deviceAddress, runningTarget, statusHint } from '@/utils/device';
import { readList, savePreference } from '@/utils/storage';

const favoritesKey = 'adb_toolkit_favorites';

export default {
  name: 'AdbToolbar',
  props: {
    items: { type: Array, default: () => [] },
    onlineDevices: { type: Array, default: () => [] },
    commandOptions: { type: Array, default: () => COMMAND_OPTIONS },
    target: { type: String, default: '' },
    running: { type: Map, required: true }
  },
  emits: ['add-item', 'fill-ip', 'reset-groups', 'exec-command', 'update:target'],
  data() {
    return {
      freeCommandText: '', refillTarget: '',
      history: [], historyIndex: -1, draft: '',
      favorites: readList(favoritesKey)
    };
  },
  computed: {
    cmd() {
      return this.freeCommandText.trim();
    },
    favorite() {
      return this.favorites.includes(this.cmd);
    },
    selectedAddress() {
      if (this.target.startsWith('dev:')) return this.target.slice(4);
      const group = this.items.find(item => 'item:' + item.id === this.target);
      return group ? deviceAddress(group.commandForm) : '';
    },
    invalidTarget() {
      return this.target !== '' && !this.selectedAddress;
    },
    executionTarget() {
      return runningTarget(this.selectedAddress, this.cmd, this.onlineDevices);
    },
    blocked() {
      return statusHint(this.onlineDevices.find(dev => dev.id === this.executionTarget));
    },
    busy() {
      return this.running.has(this.executionTarget);
    },
    execTooltip() {
      if (this.invalidTarget) return '请重新选择目标';
      if (this.blocked) return this.blocked;
      return this.executionTarget ? '执行目标 ' + this.executionTarget : '使用 ADB 默认目标';
    }
  },
  methods: {
    deviceAddress, connectionType,
    onPresetSelect(select) {
      this.refill({ cmd: select.value });
      select.value = '';
    },
    refill({ cmd, target }) {
      this.freeCommandText = cmd;
      this.refillTarget = target || '';
      this.historyIndex = -1;
      this.$refs.command.focus();
    },
    toggleFavorite() {
      if (this.favorite) this.favorites = this.favorites.filter(cmd => cmd !== this.cmd);
      else this.favorites.unshift(this.cmd);
      savePreference(favoritesKey, JSON.stringify(this.favorites));
    },
    browseHistory(direction) {
      const index = this.historyIndex + direction;
      if (index < -1 || index >= this.history.length) return;
      if (this.historyIndex === -1) this.draft = this.freeCommandText;
      this.historyIndex = index;
      this.freeCommandText = index === -1 ? this.draft : this.history[index];
      this.refillTarget = '';
    },
    handleExec() {
      if (this.busy || this.invalidTarget || this.blocked) return;
      const cmd = this.cmd;
      if (!cmd) return message.warning('请输入自由命令');
      this.history = [cmd, ...this.history.filter(value => value !== cmd)].slice(0, 20);
      this.historyIndex = -1;
      this.refillTarget = '';
      this.$emit('exec-command', { cmd, target: this.selectedAddress, op: 'free' });
    }
  }
};
</script>

<style scoped>
.toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  margin-bottom: 18px;
}
h1 {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 0 auto 0 0;
  font-size: 21px;
  letter-spacing: -.5px;
}
h1 span {
  background: var(--primary);
  color: white;
  font: 600 18px/32px monospace;
  width: 32px;
  text-align: center;
  border-radius: 8px;
}
.command {
  display: grid;
  grid-template-columns: 1fr 1.3fr 2fr auto 84px;
  align-items: end;
  gap: 10px;
  padding: 18px;
}
.review { grid-column: 1 / -1; color: #935209; overflow-wrap: anywhere; font-size: 13px; }
@media (max-width: 900px) {
  .command { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) auto auto; }
  .command-target { grid-column: 2 / -1; }
  .command-text { grid-column: 1 / 3; }
}
@media (max-width: 680px) {
  h1 { width: 100%; margin-bottom: 6px; }
  .toolbar button { flex: 1 0 40%; }
  .command { grid-template-columns: 1fr 1fr; }
  .command .field { grid-column: 1 / -1; }
}
</style>
