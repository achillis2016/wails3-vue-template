import { ref, watch } from 'vue';
import { defineStore } from 'pinia';

const STORAGE_KEY = 'demo01-theme';

function load(): boolean {
  const stored = localStorage.getItem(STORAGE_KEY);
  if (stored !== null) return stored === 'dark';
  return window.matchMedia('(prefers-color-scheme: dark)').matches;
}

function apply(isDark: boolean) {
  document.documentElement.setAttribute('data-theme', isDark ? 'dark' : 'light');
}

export const useThemeStore = defineStore('theme', () => {
  const isDark = ref(load());
  apply(isDark.value);

  watch(isDark, (val) => {
    localStorage.setItem(STORAGE_KEY, val ? 'dark' : 'light');
    apply(val);
  });

  function toggle() {
    isDark.value = !isDark.value;
  }

  return { isDark, toggle };
});
