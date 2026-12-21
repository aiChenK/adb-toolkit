<template>
  <section v-for="{ item, target, device, busy, blocked } in rows" :key="item.id" class="panel">
    <header>
      <button class="toggle" :aria-expanded="openIds.includes(item.id)"
        :aria-controls="'group-' + item.id" @click="toggle(item.id)">
        <strong>{{ item.title }}</strong>
        <span>{{ target }}</span>
      </button>
      <span v-if="busy" role="status">执行中…</span>
      <span v-if="item.id === openIds[0]" class="active-group">当前分组</span>
      <button v-else class="link" @click="activate(item.id)">设为当前</button>
      <button class="link" @click="$emit('rename-group', item)">重命名</button>
      <button class="link danger" @click="$emit('remove-group', item)">删除分组</button>
    </header>

    <div v-show="openIds.includes(item.id)" :id="'group-' + item.id" class="group-body"
      @focusin="activate(item.id)">
      <div class="row">
        <label class="field grow">
          <span>设备地址 / 序列号</span>
          <input v-model="item.commandForm.ip" spellcheck="false" placeholder="IP、IP:端口或序列号" />
        </label>
        <label class="field port">
          <span>端口</span>
          <input v-if="!item.commandForm.ip.trim() || usesPort(item.commandForm.ip)"
            v-model="item.commandForm.port" inputmode="numeric" placeholder="默认 5555" />
          <input v-else disabled placeholder="无需填写" />
        </label>
        <div v-if="isWirelessTarget(target)" class="actions">
          <button :disabled="busy || !!device" @click="execute({ target, op: 'connect' }, item)">连接</button>
          <button :disabled="busy || device?.status === 'unauthorized'"
            @click="execute({ target, op: 'reconnect' }, item)">重连</button>
          <button :disabled="busy || !device || device.status === 'unauthorized'"
            @click="execute({ target, op: 'disconnect' }, item)">断开</button>
        </div>
        <span v-if="target" class="hint" :class="{ warning: statusHint(device) }">
          {{ statusHint(device) || (device ? '在线 · ' + connectionType(device) : '未在设备列表中') }}
        </span>
      </div>

      <div class="row">
        <label class="field grow">
          <span>代理地址</span>
          <input v-model="item.commandForm.proxyAddr" placeholder="例如 192.168.1.50:8888" />
        </label>
        <div class="actions">
          <button class="primary" :disabled="blocked || !item.commandForm.proxyAddr.trim()"
            @click="execute({ target, op: 'setProxy', proxyAddr: item.commandForm.proxyAddr.trim() }, item)">设置代理</button>
          <button :disabled="blocked" @click="execute({ target, op: 'delProxy' }, item)">清除代理</button>
          <button :disabled="blocked || !originals.has(target)"
            @click="execute({ target, op: 'restoreProxy' }, item)">恢复原代理</button>
        </div>
      </div>
      <div class="readback">
        设备当前代理 · <strong>{{ proxies.has(target) ? proxies.get(target) || '未设置' : '未读取' }}</strong>
        <button class="link" :disabled="blocked" @click="execute({ target, op: 'getProxy' }, item)">刷新代理</button>
        <span v-if="originals.has(target)">首次修改前 · {{ originals.get(target) || '未设置' }}</span>
      </div>

      <ApplicationControls :item="item" :target="target" :online="device?.status === 'device'"
        :blocked="blocked" :execute="execute" />
    </div>
  </section>
</template>

<script>
import { deviceAddress, usesPort, connectionType, isWirelessTarget, statusHint } from '@/utils/device';
import ApplicationControls from './ApplicationControls.vue';

export default {
  name: 'DeviceGroupList',
  components: { ApplicationControls },
  props: {
    items: { type: Array, required: true },
    devices: { type: Array, required: true },
    openIds: { type: Array, required: true },
    running: { type: Map, required: true },
    proxies: { type: Map, required: true },
    originals: { type: Map, required: true },
    execute: { type: Function, required: true }
  },
  emits: ['update:openIds', 'rename-group', 'remove-group'],
  computed: {
    rows() {
      return this.items.map(item => {
        const target = deviceAddress(item.commandForm);
        const device = this.devices.find(dev => dev.id === target);
        const busy = this.running.has(target);
        return { item, target, device, busy, blocked: busy || !target || !!statusHint(device) };
      });
    }
  },
  methods: {
    usesPort, isWirelessTarget, connectionType, statusHint,
    toggle(id) {
      if (this.openIds.includes(id)) {
        this.$emit('update:openIds', this.openIds.filter(value => value !== id));
      } else {
        this.activate(id);
      }
    },
    activate(id) {
      if (id === this.openIds[0]) return;
      this.$emit('update:openIds', [id, ...this.openIds.filter(value => value !== id)]);
    }
  }
};
</script>

<style scoped>
header, .toggle, .actions, .row, .readback {
  display: flex;
  align-items: center;
  gap: 10px;
}
header, .row, .actions, .readback { flex-wrap: wrap; }
header { padding: 10px 18px; }
.active-group { font-size: 13px; font-weight: 600; color: var(--primary); }
.toggle {
  flex: 1;
  padding: 0;
  border: 0;
  background: transparent;
  white-space: normal;
  overflow-wrap: anywhere;
  text-align: left;
}
.toggle::before {
  content: '';
  width: 6px;
  height: 6px;
  flex-shrink: 0;
  border: solid currentColor;
  border-width: 0 2px 2px 0;
  transform: rotate(-45deg);
}
.toggle[aria-expanded="true"]::before { transform: rotate(45deg); }
.toggle span, .readback, .hint { font-size: 13px; color: var(--muted); }
.group-body { padding: 16px 18px 18px; border-top: 1px solid var(--border); }
.row { align-items: end; }
.row + .row { margin-top: 14px; }
.grow { flex: 1 1 240px; }
.port { width: 100px; }
.hint { padding: 8px 0; }
.warning { color: #935209; }
.readback { gap: 4px 8px; margin-top: 4px; overflow-wrap: anywhere; }
.readback strong { color: #1e293b; }
@media (max-width: 620px) {
  .grow { flex-basis: 150px; }
  .port { width: 84px; }
  .toggle { flex-basis: 100%; display: grid; grid-template-columns: 8px minmax(0, 1fr); gap: 4px 8px; }
  .toggle span { grid-column: 2; }
  .actions { width: 100%; gap: 6px; }
  .actions button { flex: 1; padding-inline: 6px; }
  .hint { padding: 0; }
}
</style>
