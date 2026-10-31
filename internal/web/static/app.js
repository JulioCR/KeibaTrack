(function () {
  // Venue tabs (phones): show one venue at a time. Without JS every venue is shown.
  var tabs = document.querySelectorAll('.tab');
  tabs.forEach(function (tab) {
    tab.addEventListener('click', function () {
      tabs.forEach(function (t) { t.classList.toggle('active', t === tab); });
      document.querySelectorAll('.venue').forEach(function (v) {
        v.classList.toggle('active', v.id === tab.dataset.target);
      });
    });
  });

  // Date strip: scroll the current day into view.
  var current = document.querySelector('.chip-day.active');
  if (current) current.scrollIntoView({ inline: 'center', block: 'nearest' });

  // Theme toggle: flips between light and dark, remembering the choice.
  var btn = document.querySelector('.theme-toggle');
  if (btn) {
    btn.addEventListener('click', function () {
      var root = document.documentElement;
      var dark = root.dataset.theme
        ? root.dataset.theme === 'dark'
        : window.matchMedia('(prefers-color-scheme: dark)').matches;
      var next = dark ? 'light' : 'dark';
      root.dataset.theme = next;
      try { localStorage.setItem('theme', next); } catch (e) {}
    });
  }
})();
