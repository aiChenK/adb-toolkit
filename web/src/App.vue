<template>
  <main>
    <AdbForm />
    <div class="notices" role="status">
      <div v-for="notice in notices" :key="notice.id" :class="notice.type">
        {{ notice.text }}
      </div>
    </div>
  </main>
</template>

<script>
import AdbForm from './components/AdbForm.vue';
import { notices } from './utils/message';

export default {
  name: 'App',
  components: { AdbForm },
  setup() {
    return { notices };
  }
};
</script>

<style>
* { box-sizing: border-box; }

body {
  margin: 0;
  background: #f4f6fa;
  color: #1e293b;
  font: 14px/1.5 -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
  --primary: #175cd3;
  --border: #dce2eb;
  --muted: #59677d;
  --danger: #bf2935;
}

#app {
  width: min(1200px, 94%);
  margin: 24px auto;
}

.panel {
  margin-bottom: 16px;
  background: white;
  border: 1px solid var(--border);
  border-radius: 10px;
  box-shadow: 0 2px 4px #1a2c4806;
}

button, input, select {
  min-width: 0;
  min-height: 36px;
  padding: 6px 10px;
  font: inherit;
  color: inherit;
  background: white;
  border: 1px solid #cdd6e2;
  border-radius: 6px;
}

input, select { width: 100%; }
input::placeholder { color: #828da0; }
button, select { cursor: pointer; }
button { white-space: nowrap; }
button:disabled { opacity: .65; cursor: not-allowed; }
button:hover, select:hover, input:hover { border-color: var(--primary); }
button:hover { color: var(--primary); background: #f2f7ff; }
:focus-visible { outline: 2px solid #4385e9; outline-offset: 2px; }

button.primary { background: var(--primary); border-color: var(--primary); color: white; }
button.primary:hover { background: #1047a8; }
button.link { color: var(--primary); border: 0; background: transparent; padding: 3px 5px; min-height: 28px; }
button.link:hover { text-decoration: underline; }
button.danger { color: var(--danger); }
button.danger:hover { border-color: var(--danger); background: #fff3f2; }

.field {
  display: grid;
  gap: 6px;
  min-width: 0;
}

.field > :first-child {
  font-size: 13px;
  font-weight: 500;
  color: var(--muted);
}

.notices {
  position: fixed;
  top: 16px;
  left: 50%;
  transform: translateX(-50%);
  width: max-content;
  max-width: 94%;
  pointer-events: none;
  overflow-wrap: anywhere;
}

.notices > div {
  margin-bottom: 8px;
  padding: 10px 16px;
  background: white;
  border-radius: 6px;
  border-left: 4px solid var(--primary);
  box-shadow: 0 4px 20px #14274429;
}

.notices .success { border-color: #159366; }
.notices .warning { border-color: #db8a10; }
.notices .error { border-color: var(--danger); }
</style>
