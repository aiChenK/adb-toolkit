<template>
  <form class="panel picker" @submit.prevent="fill(false)">
    <template v-if="addresses.length">
      <label class="field">
        <span>本机网卡与 IPv4</span>
        <select v-model="ip">
          <option v-for="address in addresses" :key="address.name + address.ip" :value="address.ip">
            {{ address.name }} · {{ address.ip }}
          </option>
        </select>
      </label>
      <label class="field port">
        <span>代理端口</span>
        <input v-model.trim="port" inputmode="numeric" required pattern="[0-9]+" placeholder="8888" />
      </label>
      <button class="primary" :disabled="!activeTitle" type="submit">
        {{ activeTitle ? '填入「' + activeTitle + '」' : '请先展开分组' }}
      </button>
      <button type="button" @click="fill(true)">填充全部</button>
    </template>
    <span v-else role="status">{{ error || '正在读取本机网卡…' }}</span>
    <button v-if="error" type="button" @click="load">重试</button>
    <button class="link" type="button" @click="$emit('close')">关闭</button>
  </form>
</template>

<script>
import { fetchLocalAddresses } from '@/api/system';
import { message } from '@/utils/message';
import { readPreference, savePreference } from '@/utils/storage';

const portKey = 'adb_toolkit_proxy_port';

export default {
  props: { activeTitle: String },
  emits: ['fill', 'close'],
  data() {
    return { addresses: [], ip: '', port: readPreference(portKey) || '8888', error: '' };
  },
  mounted() {
    this.load();
  },
  methods: {
    async load() {
      this.error = '';
      try {
        this.addresses = await fetchLocalAddresses();
        this.ip = this.addresses[0].ip;
      } catch (error) {
        this.error = error.message;
      }
    },
    fill(all) {
      if (!/^\d+$/.test(this.port) || Number(this.port) < 1 || Number(this.port) > 65535) {
        return message.warning('请输入 1–65535 之间的整数端口');
      }
      if (!all && !this.activeTitle) return;
      savePreference(portKey, this.port);
      this.$emit('fill', this.ip + ':' + Number(this.port), all);
    }
  }
};
</script>

<style scoped>
.picker { display: flex; flex-wrap: wrap; gap: 10px; align-items: end; padding: 16px 18px; }
.picker > :first-child { flex: 1 1 200px; }
.port { width: 94px; }
button { max-width: 100%; overflow: hidden; text-overflow: ellipsis; }
</style>
