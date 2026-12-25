(function () {
  const STORAGE_KEY = 'color-scheme';
  const meta = document.querySelector('meta[name="color-scheme"]');

  function getStoredScheme() {
    try {
      const val = localStorage.getItem(STORAGE_KEY);
      return val === 'light' || val === 'dark' ? val : null;
    } catch (_) {
      return null;
    }
  }

  function applyScheme(value) {
    if (meta) {
      meta.content = value === 'light' || value === 'dark' ? value : 'light dark';
    }
  }

  function getSystemScheme() {
    return window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
  }

  function getCurrentRenderedScheme() {
    return getStoredScheme() || getSystemScheme();
  }

  function updateToggleButtons() {
    const current = getCurrentRenderedScheme();
    const isDark = current === 'dark';
    document.querySelectorAll('[data-theme-toggle]').forEach((btn) => {
      btn.setAttribute('aria-pressed', String(isDark));
      btn.setAttribute('aria-label', isDark ? '라이트 모드로 전환' : '다크 모드로 전환');
      btn.setAttribute('title', isDark ? '라이트 모드로 전환' : '다크 모드로 전환');
      const icon = btn.querySelector('[data-theme-icon]');
      if (icon) {
        icon.textContent = isDark ? '☀️' : '🌙';
      }
    });
  }

  function toggleTheme() {
    const current = getCurrentRenderedScheme();
    const target = current === 'dark' ? 'light' : 'dark';
    const system = getSystemScheme();

    try {
      if (target === system) {
        localStorage.removeItem(STORAGE_KEY);
        applyScheme(null);
      } else {
        localStorage.setItem(STORAGE_KEY, target);
        applyScheme(target);
      }
    } catch (_) {
      applyScheme(target);
    }
    updateToggleButtons();
  }

  // Apply synchronously before first paint to prevent FOUC
  applyScheme(getStoredScheme());

  // Cross-tab synchronization
  window.addEventListener('storage', (e) => {
    if (e.key === STORAGE_KEY) {
      applyScheme(getStoredScheme());
      updateToggleButtons();
    }
  });

  if (window.matchMedia) {
    const mq = window.matchMedia('(prefers-color-scheme: dark)');
    if (typeof mq.addEventListener === 'function') {
      mq.addEventListener('change', updateToggleButtons);
    }
  }

  document.addEventListener('DOMContentLoaded', () => {
    updateToggleButtons();
    document.querySelectorAll('[data-theme-toggle]').forEach((btn) => {
      btn.addEventListener('click', toggleTheme);
    });
  });
})();
