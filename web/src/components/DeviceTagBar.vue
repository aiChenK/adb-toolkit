<template>
  <section class="device-bar" aria-label="设备连接">
    <header>
      <strong>设备连接 · {{ devices.length }}</strong>
      <span v-if="devices.length">{{ activeTitle ? '点击设备填入「' + activeTitle + '」' : '请先展开目标分组' }}</span>
      <button class="link" :disabled="loading" @click="$emit('refresh')">{{ loading ? '刷新中…' : '刷新设备' }}</button>
    </header>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <p v-else-if="!devices.length && !loading">
      暂无设备。请开启 USB 调试并连接数据线，或在分组中填写无线调试地址和连接端口，点击「连接」。
    </p>
    <div v-if="devices.length" class="devices">
      <div v-for="device in devices" :key="device.id" class="device">
        <button class="identity" :class="{ online: device.status === 'device' }"
          :disabled="device.status !== 'device' || !activeTitle" @click="$emit('apply-device', device)">
          <strong>{{ device.model || '型号未知' }}</strong>
          · {{ connectionType(device) }} · {{ statusHint(device) || '在线' }}
          <span>{{ device.id }}</span>
        </button>
        <template v-if="isWirelessTarget(device.id) && device.status !== 'unauthorized'">
          <button class="link" :disabled="running.has(device.id)"
            @click="$emit('exec-op', { target: device.id, op: 'reconnect' })">重连</button>
          <button class="link danger" :disabled="running.has(device.id)"
            @click="$emit('exec-op', { target: device.id, op: 'disconnect' })">断开</button>
        </template>
      </div>
    </div>
  </section>
</template>

<script>
import { connectionType, isWirelessTarget, statusHint } from '@/utils/device';

export default {
  name: 'DeviceTagBar',
  props: {
    devices: { type: Array, required: true },
    running: { type: Map, required: true },
    loading: Boolean,
    error: String,
    activeTitle: String
  },
  emits: ['apply-device', 'refresh', 'exec-op'],
  methods: { connectionType, isWirelessTarget, statusHint }
};
</script>

<style scoped>
.device-bar { margin: 0 2px 16px; font-size: 13px; color: var(--muted); overflow-wrap: anywhere; }
header, .devices, .device { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; }
header strong { color: #1e293b; font-size: 14px; }
header button { margin-left: auto; }
p { margin: 4px 0; }
.error { white-space: pre-wrap; color: var(--danger); }
.devices { margin-top: 6px; gap: 10px 18px; }
.device { min-width: 0; gap: 2px; }
.identity {
  padding: 5px 10px;
  background: #fff8e6;
  border-color: #f2d597;
  color: #935209;
  white-space: normal;
  text-align: left;
}
.identity span { display: block; font-family: monospace; }
.identity.online { background: #e7f8ef; border-color: #a0dec2; color: #10704a; }
.identity:disabled { opacity: 1; }
.identity:hover { border-color: currentColor; }
</style>
