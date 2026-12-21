<template>
  <div class="adb-container">
    <AdbToolbar
      ref="toolbar"
      :items="items"
      :online-devices="onlineDevices"
      :running="running"
      v-model:target="toolbarTarget"
      @add-item="addItem"
      @fill-ip="showPicker = !showPicker"
      @reset-groups="resetGroups"
      @exec-command="execute"
    />

    <LocalProxyPicker v-if="showPicker" :active-title="activeGroup?.title"
      @fill="fillProxy" @close="showPicker = false" />

    <DeviceTagBar
      :devices="onlineDevices"
      :active-title="activeGroup?.title"
      :running="running"
      :loading="loading"
      :error="deviceError"
      @refresh="fetchConnectedDevices"
      @apply-device="applyDeviceToActive"
      @exec-op="execute"
    />

    <DeviceGroupList
      :items="items"
      :devices="onlineDevices"
      v-model:openIds="openIds"
      :running="running"
      :proxies="proxies"
      :originals="originals"
      :execute="execute"
      @rename-group="renameGroup"
      @remove-group="removeGroup"
    />

    <LogConsole
      :logs="resultData"
      :running="running"
      @cancel="cancelCommand"
      @refill="$refs.toolbar.refill($event)"
      @clear-logs="clearResultData"
    />
  </div>
</template>

<script>
import { message } from '@/utils/message';
import { execAdbCommand, fetchDevices } from '@/api/adb';
import { MAX_GROUP_COUNT, OP_LABELS } from '@/constants/commands';
import { runningTarget, statusHint } from '@/utils/device';
import {
  newDeviceGroup,
  loadStoredDeviceGroups,
  saveStoredDeviceGroups,
  clearStoredDeviceGroups,
  loadOriginalProxies,
  saveOriginalProxy
} from '@/utils/storage';
import AdbToolbar from './AdbToolbar.vue';
import DeviceTagBar from './DeviceTagBar.vue';
import LogConsole from './LogConsole.vue';
import DeviceGroupList from './DeviceGroupList.vue';
import LocalProxyPicker from './LocalProxyPicker.vue';

export default {
  name: 'AdbForm',
  components: { AdbToolbar, DeviceTagBar, LogConsole, DeviceGroupList, LocalProxyPicker },
  data() {
    const items = loadStoredDeviceGroups() || [newDeviceGroup('设备 1')];
    return {
      items,
      openIds: [items[0].id],
      running: new Map(),
      resultData: [],
      nextLogId: 0,
      onlineDevices: [],
      loading: false,
      deviceError: '',
      toolbarTarget: '',
      showPicker: false,
      proxies: new Map(),
      originals: loadOriginalProxies()
    };
  },
  computed: {
    activeGroup() {
      return this.items.find(item => item.id === this.openIds[0]);
    }
  },
  watch: {
    items: { handler: saveStoredDeviceGroups, deep: true }
  },
  mounted() {
    this.fetchConnectedDevices();
  },
  methods: {
    async fetchConnectedDevices() {
      this.loading = true;
      this.deviceError = '';
      try {
        this.onlineDevices = await fetchDevices();
      } catch (error) {
        this.onlineDevices = [];
        this.deviceError = error.message;
      } finally {
        this.loading = false;
      }
      const online = new Set(this.onlineDevices.filter(dev => dev.status === 'device').map(dev => dev.id));
      for (const target of this.proxies.keys()) {
        if (!online.has(target)) this.proxies.delete(target);
      }
      if (this.toolbarTarget.startsWith('dev:') && !online.has(this.toolbarTarget.slice(4))) {
        this.toolbarTarget = 'missing';
        message.warning('已选设备不可用，请重新选择执行目标');
      }
    },
    applyDeviceToActive(dev) {
      const group = this.activeGroup;
      if (!group) return message.warning('请先展开要填充的设备分组');
      group.commandForm.ip = dev.id;
      group.commandForm.port = '';
      this.toolbarTarget = 'dev:' + dev.id;
      message.success(`已将设备 ${dev.id} 填入「${group.title}」并设为执行目标`);
    },
    fillProxy(address, all) {
      const groups = all ? this.items : [this.activeGroup];
      for (const group of groups) group.commandForm.proxyAddr = address;
      this.showPicker = false;
      message.success('已填入' + (all ? '全部分组' : '当前分组') + '，点击「设置代理」后写入设备');
    },
    async execute(payload, item) {
      const { target, op, cmd, packageName } = payload;
      const key = runningTarget(target, cmd, this.onlineDevices);
      if (this.running.has(key)) return;
      const device = this.onlineDevices.find(dev => dev.id === key);
      const connection = ['connect', 'disconnect', 'reconnect'].includes(op);
      if (!connection && statusHint(device)) return message.warning(statusHint(device));

      const proxy = ['getProxy', 'setProxy', 'delProxy', 'restoreProxy'].includes(op);
      if (op === 'setProxy') {
        const port = payload.proxyAddr.match(/^[^\s]+:(\d+)$/)?.[1];
        if (!port || Number(port) < 1 || Number(port) > 65535) {
          return message.warning('请填写代理主机和 1–65535 之间的端口');
        }
      }
      if (op === 'restoreProxy') {
        const proxyAddr = this.originals.get(target);
        if (proxyAddr === undefined) return message.warning('此设备没有可恢复的代理记录');
        payload = { target, op: proxyAddr ? 'setProxy' : 'delProxy', proxyAddr };
      }
      const action = op === 'free' ? cmd : OP_LABELS[op];
      const detail = payload.op === 'delProxy' ? '未设置' : payload.proxyAddr || packageName;
      const title = [action, detail, item?.title].filter(Boolean).join(' · ');
      const entry = {
        id: ++this.nextLogId, time: new Date().toTimeString().slice(0, 8),
        title, target: key || 'ADB 默认', cmd
      };
      const started = performance.now();
      const controller = new AbortController();
      this.running.set(key, { title, target: entry.target, controller });
      const { signal } = controller;
      let readingOriginal = false;
      try {
        if (proxy) this.proxies.delete(target);
        if (proxy && op !== 'getProxy' && !this.originals.has(target)) {
          readingOriginal = true;
          const original = await execAdbCommand({ target, op: 'getProxy' }, signal);
          saveOriginalProxy(target, original);
          this.originals.set(target, original);
          readingOriginal = false;
        }
        const output = await execAdbCommand(payload, signal);
        if (proxy) {
          this.proxies.set(target, output);
          if (op === 'restoreProxy') {
            saveOriginalProxy(target, undefined);
            this.originals.delete(target);
          }
          entry.data = '设备代理：' + (output || '未设置');
          if (op !== 'getProxy') entry.data += '（已回读核对，未测试网络连通性）';
        } else if (op === 'listPackages') {
          entry.data = output.join('\n') || '未找到已安装应用';
        } else if (op === 'getAppInfo') {
          entry.data = `版本 ${output.versionName || '未知'} (${output.versionCode})\n${output.path}`;
        } else {
          entry.data = output || '执行成功（无输出）';
        }
        entry.status = '成功';
        if (!['listPackages', 'getAppInfo'].includes(op)) {
          message.success(proxy ? entry.data : '执行成功');
        }
        return output;
      } catch (error) {
        entry.status = signal.aborted ? '已取消' : error.name === 'TimeoutError' ? '结果未知' : '失败';
        entry.data = (readingOriginal ? '无法保存原代理供恢复，未写入设备。' : '') + error.message;
        message.error(entry.data.split('\n')[0].slice(0, 140) + ' · 详见执行日志');
      } finally {
        entry.duration = Math.round(performance.now() - started);
        this.resultData.unshift(entry);
        if (this.resultData.length > 50) this.resultData.pop();
        this.running.delete(key);
        if (connection || op === 'free' || !device || entry.status !== '成功') this.fetchConnectedDevices();
      }
    },
    cancelCommand(target) {
      this.running.get(target)?.controller.abort();
    },
    addItem() {
      if (this.items.length >= MAX_GROUP_COUNT) {
        message.error(`最多添加 ${MAX_GROUP_COUNT} 个设备分组`);
        return;
      }
      const newTitle = prompt('请输入新设备组名称', `设备 ${this.items.length + 1}`);
      if (newTitle?.trim()) {
        const group = newDeviceGroup(newTitle.trim());
        this.items.push(group);
        this.openIds = [group.id];
      }
    },
    removeGroup(item) {
      if (this.items.length <= 1) return message.error('至少保留一个设备分组');
      if (!window.confirm(`确定删除分组「${item.title}」及其本地配置吗？`)) return;
      this.items = this.items.filter(group => group.id !== item.id);
      this.openIds = this.openIds.filter(id => id !== item.id);
      if (!this.openIds.length) this.openIds = [this.items[0].id];
      if (this.toolbarTarget === 'item:' + item.id) this.toolbarTarget = 'missing';
    },
    clearResultData() {
      this.resultData = [];
      message.info('日志结果区已清空');
    },
    renameGroup(item) {
      const newTitle = prompt('请输入新的设备组名称', item.title);
      if (newTitle !== null) {
        const trimmed = newTitle.trim();
        if (!trimmed) {
          message.warning('设备组名称不能为空');
          return;
        }
        item.title = trimmed;
        message.success(`已重命名为: ${trimmed}`);
      }
    },
    resetGroups() {
      if (!window.confirm('确定要清除本地保存的设备组配置并恢复为默认初始状态吗？')) return;
      clearStoredDeviceGroups();
      this.items = [newDeviceGroup('设备 1')];
      this.openIds = [this.items[0].id];
      if (this.toolbarTarget.startsWith('item:')) this.toolbarTarget = 'missing';
      message.success('设备组配置已恢复为默认状态');
    }
  }
};
</script>

<style scoped>
.adb-container {
  text-align: left;
}
</style>
