(function () {
  'use strict';

  const LANGS = [
    ['ru', 'Русский'], ['en', 'English'], ['ua', 'Українська'],
    ['pl', 'Polski'], ['de', 'Deutsch'], ['fr', 'Français'], ['es', 'Español']
  ];

  const S = {
    cfg: null,
    lang: 'ru',
    locales: {},
    module: 'articles',
    files: [],
    selected: new Set(),
    options: {},
    result: null,
    syncResult: null,
    busy: false
  };

  const $ = (sel) => document.querySelector(sel);
  const $$ = (sel) => Array.from(document.querySelectorAll(sel));

  function t(key) {
    const d = S.locales[S.lang] || S.locales.ru || {};
    if (d[key] !== undefined) return d[key];
    const ru = S.locales.ru || {};
    return ru[key] !== undefined ? ru[key] : key;
  }

  function esc(v) {
    return String(v === undefined || v === null ? '' : v)
      .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;').replace(/'/g, '&#39;');
  }

  function toast(msg, type) {
    const el = document.createElement('div');
    el.className = 'toast ' + (type || 'ok');
    el.textContent = msg;
    $('#toasts').appendChild(el);
    setTimeout(() => el.remove(), 3600);
  }

  async function api(path, method, body) {
    const opts = { method: method || 'GET', headers: {} };
    if (body !== undefined) {
      opts.headers['Content-Type'] = 'application/json';
      opts.body = JSON.stringify(body);
    }
    const resp = await fetch(path, opts);
    let data;
    try { data = await resp.json(); } catch (e) { throw new Error('Invalid server response'); }
    if (!data || !data.ok) throw new Error((data && data.error) || ('HTTP ' + resp.status));
    return data.data;
  }

  function currentSite() {
    if (!S.cfg) return '';
    if (S.cfg.active_site) return S.cfg.active_site;
    return (S.cfg.sites && S.cfg.sites.length) ? S.cfg.sites[0].domain : '';
  }

  function siteObj(domain) {
    if (!S.cfg || !S.cfg.sites) return null;
    return S.cfg.sites.find(s => s.domain === domain) || null;
  }

  function keyFor(module) {
    const st = siteObj(currentSite());
    return st && st.keys ? (st.keys[module] || '') : '';
  }

  function moduleDef(key) {
    if (!S.cfg || !S.cfg.modules) return null;
    return S.cfg.modules.find(m => m.Key === key) || null;
  }

  function applyStaticI18n() {
    document.documentElement.lang = S.lang === 'ua' ? 'uk' : S.lang;
    document.title = t('app_title');
    $$('[data-i18n]').forEach(el => {
      const k = el.getAttribute('data-i18n');
      const val = t(k);
      if (val !== undefined) el.textContent = val;
    });
  }

  function populateLangSelect() {
    const sel = $('#langSelect');
    sel.innerHTML = LANGS.map(([code, label]) =>
      `<option value="${code}"${code === S.lang ? ' selected' : ''}>${esc(label)}</option>`
    ).join('');
  }

  function renderNav() {
    const nav = $('#nav');
    const items = [{ key: '_all', icon: '🔄', label: t('all_data') }].concat(
      (S.cfg.modules || []).map(m => ({ key: m.Key, icon: m.Icon, label: t(m.Key) }))
    );
    nav.innerHTML = items.map((it, i) => {
      const sep = (i === 1) ? '<div class="nav-sep"></div>' : '';
      return sep + `<button class="nav-item${S.module === it.key ? ' active' : ''}" data-mod="${it.key}">
        <span class="ico">${esc(it.icon)}</span><span>${esc(it.label)}</span></button>`;
    }).join('');
    $$('.nav-item').forEach(btn => btn.addEventListener('click', () => {
      S.module = btn.getAttribute('data-mod');
      S.selected.clear();
      S.result = null;
      S.syncResult = null;
      S.files = [];
      S.options = {};
      renderAll();
      if (S.module !== '_all') loadFiles();
    }));
  }

  function renderSiteSelect() {
    const sel = $('#siteSelect');
    const sites = (S.cfg && S.cfg.sites) || [];
    const active = currentSite();
    if (!sites.length) {
      sel.innerHTML = '<option value="">—</option>';
    } else {
      sel.innerHTML = sites.map(s =>
        `<option value="${esc(s.domain)}"${s.domain === active ? ' selected' : ''}>${esc(s.domain)}</option>`
      ).join('');
    }
    const keyCount = sites.filter(s => s.keys && Object.values(s.keys).some(v => v && String(v).trim())).length;
    const dot = $('#siteStatus');
    dot.className = 'dot ' + (sites.length && keyCount ? 'ok' : (sites.length ? 'err' : ''));
    $('#dataDirLabel').textContent = S.cfg ? (S.cfg.data_dir || '') : '';
  }

  function hideSections() {
    ['#emptyState', '#keyBar', '#moduleView', '#syncView', '#stylesView'].forEach(id => { $(id).hidden = true; });
  }

  function renderAll() {
    applyStaticI18n();
    populateLangSelect();
    renderSiteSelect();
    renderNav();
    hideSections();
    const site = currentSite();
    if (!site) {
      $('#crumb').textContent = '';
      $('#pageTitle').textContent = t('app_title');
      $('#pageDesc').textContent = t('app_sub');
      $('#emptyState').hidden = false;
      return;
    }
    if (S.module === '_all') {
      $('#crumb').textContent = t('modules');
      $('#pageTitle').textContent = t('all_data');
      $('#pageDesc').textContent = t('download_desc') + ' · ' + t('upload_desc');
      $('#syncView').hidden = false;
      renderSync();
      return;
    }
    const def = moduleDef(S.module);
    if (!def) return;
    $('#crumb').textContent = t('modules');
    $('#pageTitle').textContent = t(S.module);
    $('#pageDesc').textContent = S.module === 'styles' ? t('styles_desc') : t('download_desc') + ' · ' + t('upload_desc');
    renderKeyBar(def);
    if (S.module === 'styles') {
      $('#stylesView').hidden = false;
      renderStyles();
    } else {
      $('#moduleView').hidden = false;
      renderModule();
    }
  }

  function renderKeyBar(def) {
    const host = $('#keyBar');
    host.hidden = false;
    const site = currentSite();
    const key = keyFor(S.module);
    host.innerHTML = `
      <div class="field">
        <label>${esc(t('key'))} · <code>${esc(site)}</code></label>
        <input id="keyInput" type="text" value="${esc(key)}" placeholder="${esc(t('key_ph'))}" autocomplete="off">
      </div>
      <button id="saveKeyBtn" class="btn primary">💾 ${esc(t('save_key'))}</button>
      <button id="deleteSiteBtn" class="btn danger small">🗑 ${esc(t('delete'))}</button>`;
    $('#saveKeyBtn').addEventListener('click', async () => {
      try {
        S.cfg = await api('/api/sites/key', 'POST', { site, module: S.module, key: $('#keyInput').value });
        toast(t('key_saved'), 'ok');
        renderAll();
      } catch (e) { toast(e.message, 'err'); }
    });
    $('#deleteSiteBtn').addEventListener('click', () => {
      if (!confirm(t('confirm_delete'))) return;
      deleteSite(site);
    });
  }

  async function deleteSite(domain) {
    try {
      S.cfg = await api('/api/sites/delete', 'POST', { domain });
      toast(t('site_deleted'), 'ok');
      S.module = 'articles';
      S.files = []; S.selected.clear(); S.result = null;
      renderAll();
      loadFiles();
    } catch (e) { toast(e.message, 'err'); }
  }

  function openModal(title, html, small) {
    $('#modalTitle').textContent = title;
    $('#modalBody').innerHTML = html;
    $('#modal .modal')?.classList.toggle('small', !!small);
    $('#modal').hidden = false;
    $('#modalClose').onclick = closeModal;
    $('#modal').onclick = (ev) => { if (ev.target.id === 'modal') closeModal(); };
  }

  function closeModal() {
    $('#modal').hidden = true;
    $('#modalBody').innerHTML = '';
  }

  function openAddSite() {
    openModal(t('add_site'), `
      <label>${esc(t('active_site'))}</label>
      <input id="newDomainInput" type="text" placeholder="${esc(t('domain_ph'))}" autocomplete="off">
      <div class="modal-actions">
        <button id="cancelSiteBtn" class="btn ghost">${esc(t('cancel'))}</button>
        <button id="confirmSiteBtn" class="btn primary">${esc(t('add'))}</button>
      </div>`, true);
    const input = $('#newDomainInput');
    input.focus();
    const submit = async () => {
      const domain = input.value.trim();
      if (!domain) return;
      try {
        S.cfg = await api('/api/sites/add', 'POST', { domain });
        S.cfg = await api('/api/sites/active', 'POST', { domain });
        closeModal();
        toast(t('site_added'), 'ok');
        renderAll();
        loadFiles();
      } catch (e) { toast(e.message, 'err'); }
    };
    $('#confirmSiteBtn').addEventListener('click', submit);
    $('#cancelSiteBtn').addEventListener('click', closeModal);
    input.addEventListener('keydown', (ev) => { if (ev.key === 'Enter') submit(); });
  }

  function resultHTML(res) {
    if (!res) return '';
    const hasErr = !!res.error || (res.errors || 0) > 0;
    const parts = [];
    const add = (key, val) => {
      if (val === undefined || val === null) return;
      if (val === 0 && !['saved', 'processed', 'created', 'updated', 'errors', 'skipped'].includes(key)) return;
      parts.push(`<div>${esc(t(key))}<b>${esc(val)}</b></div>`);
    };
    add('saved', res.saved);
    add('processed', res.processed);
    add('created', res.created);
    add('updated', res.updated);
    add('errors', res.errors);
    add('skipped', res.skipped);
    add('pages', res.pages);
    const details = (res.details || []).map(d => esc(d)).join('\n');
    return `<div class="result-box ${hasErr ? 'err' : 'ok'}">
      <div class="stats">${parts.join('') || `<div>${esc(t('result'))}<b>OK</b></div>`}</div>
      ${res.error ? `<div class="result-error">${esc(res.error)}</div>` : ''}
      ${details ? `<div class="result-details">${details}</div>` : ''}
    </div>`;
  }

  async function loadFiles() {
    if (S.module === '_all') return;
    const site = currentSite();
    if (!site) return;
    try {
      S.files = await api(`/api/files?site=${encodeURIComponent(site)}&module=${encodeURIComponent(S.module)}`);
      S.selected.clear();
      if (S.module === 'styles') renderStyles(); else renderModuleFiles();
    } catch (e) { toast(e.message, 'err'); }
  }

  function formatSize(n) {
    n = Number(n || 0);
    if (n < 1024) return n + ' B';
    if (n < 1024 * 1024) return (n / 1024).toFixed(1) + ' KB';
    return (n / 1024 / 1024).toFixed(2) + ' MB';
  }

  function renderModule() {
    const host = $('#moduleView');
    const opts = S.options;
    const optInputs = `
      <div class="filters">
        <div><label>${esc(t('lang_filter'))}</label><input data-opt="lang" type="text" value="${esc(opts.lang || '')}"></div>
        <div><label>${esc(t('search_filter'))}</label><input data-opt="search" type="text" value="${esc(opts.search || '')}"></div>
        <div><label>${esc(t('category_filter'))}</label><input data-opt="category_id" type="text" value="${esc(opts.category_id || '')}"></div>
        <div><label>${esc(t('id_min'))}</label><input data-opt="id_min" type="text" value="${esc(opts.id_min || '')}"></div>
        <div><label>${esc(t('id_max'))}</label><input data-opt="id_max" type="text" value="${esc(opts.id_max || '')}"></div>
        <div><label>${esc(t('per_page'))}</label><input data-opt="per_page" type="number" min="1" max="2000" value="${esc(opts.per_page || '')}"></div>
      </div>`;
    host.innerHTML = `
      <div class="panel">
        <div class="toolbar">
          <button id="btnDownload" class="btn primary">📥 ${esc(t('download'))}</button>
          <button id="btnRefresh" class="btn ghost">↻ ${esc(t('refresh'))}</button>
          <div class="spacer"></div>
          <div class="toolbar-right">
            <select id="modeSelect" class="select">
              <option value="all">${esc(t('mode_all'))}</option>
              <option value="insert">${esc(t('mode_insert'))}</option>
              <option value="update">${esc(t('mode_update'))}</option>
            </select>
            <label class="check"><input id="dryRunCheck" type="checkbox"> ${esc(t('dry_run'))}</label>
          </div>
        </div>
        <details style="margin-top:12px"><summary class="muted" style="cursor:pointer;font-size:12px">${esc(t('download_options'))}</summary>${optInputs}</details>
        <div id="resultHost">${resultHTML(S.result)}</div>
      </div>
      <div class="panel">
        <div class="toolbar">
          <strong>${esc(t('local_files'))}</strong>
          <span id="filesCount" class="muted small"></span>
          <div class="spacer"></div>
          <button id="selAllBtn" class="btn small ghost">${esc(t('select_all'))}</button>
          <button id="deselAllBtn" class="btn small ghost">${esc(t('deselect_all'))}</button>
          <button id="uploadSelBtn" class="btn success small">${esc(t('upload_selected'))}</button>
        </div>
        <div id="filesHost"></div>
      </div>`;
    host.querySelectorAll('[data-opt]').forEach(inp => {
      inp.addEventListener('input', () => { S.options[inp.getAttribute('data-opt')] = inp.value; });
    });
    $('#btnDownload').addEventListener('click', downloadCurrent);
    $('#btnRefresh').addEventListener('click', loadFiles);
    $('#selAllBtn').addEventListener('click', () => { S.files.forEach(f => S.selected.add(f.name)); renderModuleFiles(); });
    $('#deselAllBtn').addEventListener('click', () => { S.selected.clear(); renderModuleFiles(); });
    $('#uploadSelBtn').addEventListener('click', uploadSelected);
    renderModuleFiles();
  }

  function renderModuleFiles() {
    const host = $('#filesHost');
    if (!host) return;
    const count = $('#filesCount');
    if (count) count.textContent = `(${S.files.length})`;
    if (!S.files.length) {
      host.innerHTML = `<div class="empty-files">${esc(t('no_files'))}</div>`;
      return;
    }
    host.innerHTML = `<div class="file-list">` + S.files.map(f => `
      <div class="file-row">
        <input type="checkbox" data-file="${esc(f.name)}" ${S.selected.has(f.name) ? 'checked' : ''}>
        <span class="file-name" title="${esc(f.name)}">${esc(f.name)}</span>
        <span class="file-meta">${formatSize(f.size)} · ${esc(f.modified)}</span>
        <div class="file-actions">
          <button class="btn small ghost" data-edit="${esc(f.name)}">✎ ${esc(t('edit'))}</button>
        </div>
      </div>`).join('') + `</div>`;
    host.querySelectorAll('[data-file]').forEach(chk => chk.addEventListener('change', () => {
      const name = chk.getAttribute('data-file');
      if (chk.checked) S.selected.add(name); else S.selected.delete(name);
    }));
    host.querySelectorAll('[data-edit]').forEach(btn => btn.addEventListener('click', () => openEditor(btn.getAttribute('data-edit'))));
  }

  async function downloadCurrent() {
    if (S.busy) return;
    S.busy = true;
    try {
      const res = await api('/api/download', 'POST', { site: currentSite(), module: S.module, options: S.options });
      S.result = res;
      if (res.error) toast(res.error, 'err'); else toast(t('saved_files') + ': ' + res.saved, 'ok');
      renderAll();
      await loadFiles();
    } catch (e) { toast(e.message, 'err'); }
    S.busy = false;
  }

  async function uploadSelected() {
    if (S.busy) return;
    const files = Array.from(S.selected);
    if (!files.length) { toast(t('no_files') + ' — ' + t('selected') + ' 0', 'err'); return; }
    if (!confirm(t('confirm_upload'))) return;
    S.busy = true;
    try {
      const res = await api('/api/upload', 'POST', {
        site: currentSite(), module: S.module, files,
        mode: $('#modeSelect') ? $('#modeSelect').value : 'all',
        dry_run: $('#dryRunCheck') ? $('#dryRunCheck').checked : false
      });
      S.result = res;
      if (res.error) toast(res.error, 'err'); else toast(t('updated') + ': ' + ((res.created || 0) + (res.updated || 0)), 'ok');
      renderAll();
    } catch (e) { toast(e.message, 'err'); }
    S.busy = false;
  }

  function renderStyles() {
    const host = $('#stylesView');
    const hasFile = S.files.some(f => f.name === 'style.css');
    const info = hasFile ? S.files.find(f => f.name === 'style.css') : null;
    host.innerHTML = `
      <div class="panel styles-hero">
        <div class="styles-icon">🎨</div>
        <div class="styles-info">
          <h3 style="margin:0 0 4px">style.css</h3>
          <div class="muted small">${esc(t('styles_desc'))}</div>
          <div class="swatch-bar"></div>
        </div>
        <div class="toolbar-right">
          <button id="cssDownloadBtn" class="btn primary">📥 ${esc(t('css_download'))}</button>
          <button id="cssUploadBtn" class="btn success" ${hasFile ? '' : 'disabled'}>📤 ${esc(t('css_upload'))}</button>
          ${hasFile ? `<button id="cssEditBtn" class="btn ghost">✎ ${esc(t('edit'))}</button>` : ''}
        </div>
      </div>
      <div class="panel">
        <div class="toolbar">
          <strong>${esc(t('local_files'))}</strong>
          <div class="spacer"></div>
          <button id="cssRefreshBtn" class="btn small ghost">↻ ${esc(t('refresh'))}</button>
        </div>
        ${info ? `<div class="file-list"><div class="file-row">
            <span class="file-name">style.css</span>
            <span class="file-meta">${formatSize(info.size)} · ${esc(info.modified)}</span>
          </div></div>` : `<div class="empty-files">${esc(t('css_empty'))}</div>`}
        <div id="resultHost">${resultHTML(S.result)}</div>
      </div>`;
    $('#cssDownloadBtn').addEventListener('click', downloadCurrent);
    $('#cssUploadBtn').addEventListener('click', async () => {
      if (!hasFile) { toast(t('css_empty'), 'err'); return; }
      if (!confirm(t('css_confirm'))) return;
      if (S.busy) return;
      S.busy = true;
      try {
        const res = await api('/api/upload', 'POST', { site: currentSite(), module: 'styles', files: ['style.css'], mode: 'all', dry_run: false });
        S.result = res;
        if (res.error) toast(res.error, 'err'); else toast(t('updated') + ': 1', 'ok');
        renderAll();
      } catch (e) { toast(e.message, 'err'); }
      S.busy = false;
    });
    const editBtn = $('#cssEditBtn');
    if (editBtn) editBtn.addEventListener('click', () => openEditor('style.css'));
    $('#cssRefreshBtn').addEventListener('click', loadFiles);
  }

  function openEditor(file) {
    const site = currentSite();
    openModal(`${t('editor')} · ${file}`, `<div class="muted small" style="margin-bottom:8px">${esc(t('edit_hint'))}</div>
      <textarea id="editorArea" spellcheck="false"></textarea>
      <div class="modal-actions">
        <button id="editorCancel" class="btn ghost">${esc(t('cancel'))}</button>
        <button id="editorSave" class="btn primary">💾 ${esc(t('save_file'))}</button>
      </div>`);
    const area = $('#editorArea');
    api(`/api/file?site=${encodeURIComponent(site)}&module=${encodeURIComponent(S.module)}&file=${encodeURIComponent(file)}`)
      .then(data => { area.value = data.content || ''; })
      .catch(e => { area.value = ''; toast(e.message, 'err'); });
    $('#editorCancel').addEventListener('click', closeModal);
    $('#editorSave').addEventListener('click', async () => {
      try {
        await api('/api/file', 'PUT', { site, module: S.module, file, content: area.value });
        toast(t('file_saved'), 'ok');
        closeModal();
        loadFiles();
      } catch (e) { toast(e.message, 'err'); }
    });
  }

  function renderSync() {
    const host = $('#syncView');
    const mods = S.cfg.modules || [];
    host.innerHTML = `
      <div class="panel">
        <div class="toolbar">
          <button id="syncDlBtn" class="btn primary">📥 ${esc(t('sync_download'))}</button>
          <button id="syncUpBtn" class="btn success">📤 ${esc(t('sync_upload'))}</button>
          <div class="spacer"></div>
          <select id="syncMode" class="select">
            <option value="all">${esc(t('mode_all'))}</option>
            <option value="insert">${esc(t('mode_insert'))}</option>
            <option value="update">${esc(t('mode_update'))}</option>
          </select>
          <label class="check"><input id="syncDry" type="checkbox"> ${esc(t('dry_run'))}</label>
        </div>
        <div class="sync-list">
          ${mods.map(m => `<label class="sync-check">
            <input type="checkbox" data-sync-mod="${esc(m.Key)}" checked>
            <span>${esc(m.Icon)} ${esc(t(m.Key))}</span>
            <small>${keyFor(m.Key) ? '● key' : '○ no key'}</small>
          </label>`).join('')}
        </div>
        <div id="syncResultHost"></div>
      </div>`;
    const selectedModules = () => $$('[data-sync-mod]').filter(c => c.checked).map(c => c.getAttribute('data-sync-mod'));
    $('#syncDlBtn').addEventListener('click', async () => {
      const modsSel = selectedModules();
      if (!modsSel.length) return;
      if (S.busy) return;
      S.busy = true;
      try {
        S.syncResult = await api('/api/sync/download', 'POST', { site: currentSite(), modules: modsSel });
        toast(t('result') + ': OK', 'ok');
        renderSyncResults();
      } catch (e) { toast(e.message, 'err'); }
      S.busy = false;
    });
    $('#syncUpBtn').addEventListener('click', async () => {
      const modsSel = selectedModules();
      if (!modsSel.length) return;
      if (!confirm(t('confirm_sync_upload'))) return;
      if (S.busy) return;
      S.busy = true;
      try {
        S.syncResult = await api('/api/sync/upload', 'POST', {
          site: currentSite(), modules: modsSel,
          mode: $('#syncMode').value, dry_run: $('#syncDry').checked
        });
        toast(t('result') + ': OK', 'ok');
        renderSyncResults();
      } catch (e) { toast(e.message, 'err'); }
      S.busy = false;
    });
    renderSyncResults();
  }

  function renderSyncResults() {
    const host = $('#syncResultHost');
    if (!host) return;
    if (!S.syncResult || !S.syncResult.length) { host.innerHTML = ''; return; }
    host.innerHTML = `
      <table class="sync-table">
        <thead><tr><th>${esc(t('modules'))}</th><th>${esc(t('saved_files'))}</th><th>${esc(t('processed'))}</th><th>${esc(t('updated'))}</th><th>${esc(t('errors'))}</th><th>${esc(t('result'))}</th></tr></thead>
        <tbody>${S.syncResult.map(item => {
          const r = item.result || {};
          const err = r.error || (r.errors || 0) > 0;
          return `<tr>
            <td>${esc(t(item.module))}</td>
            <td>${esc(r.saved || 0)}</td>
            <td>${esc(r.processed || 0)}</td>
            <td>${esc(r.updated || 0)}</td>
            <td>${esc(r.errors || 0)}</td>
            <td><span class="badge ${err ? 'err' : 'ok'}">${err ? esc(t('errors')) : 'OK'}</span>${r.error ? `<div class="result-error">${esc(r.error)}</div>` : ''}</td>
          </tr>`;
        }).join('')}</tbody>
      </table>`;
  }

  async function init() {
    try {
      const locResp = await fetch('/locales.json');
      S.locales = await locResp.json();
    } catch (e) { S.locales = {}; }
    let savedLang = null;
    try { savedLang = localStorage.getItem('boostore_go_lang'); } catch (e) {}
    const navLang = (navigator.language || 'ru').slice(0, 2);
    S.lang = (savedLang && S.locales[savedLang]) ? savedLang : ((S.locales[navLang] ? navLang : 'ru'));
    if (!S.locales[S.lang]) S.lang = 'ru';

    try {
      S.cfg = await api('/api/state');
    } catch (e) {
      toast(e.message, 'err');
      return;
    }
    if (S.cfg.active_site) {
      // keep active
    } else if (S.cfg.sites && S.cfg.sites.length) {
      S.cfg.active_site = S.cfg.sites[0].domain;
    }

    $('#langSelect').addEventListener('change', (ev) => {
      S.lang = ev.target.value;
      try { localStorage.setItem('boostore_go_lang', S.lang); } catch (e) {}
      renderAll();
      if (S.module !== '_all') loadFiles();
    });
    $('#siteSelect').addEventListener('change', async (ev) => {
      const domain = ev.target.value;
      if (!domain) return;
      try {
        S.cfg = await api('/api/sites/active', 'POST', { domain });
        S.files = []; S.selected.clear(); S.result = null;
        renderAll();
        if (S.module !== '_all') loadFiles();
      } catch (e) { toast(e.message, 'err'); }
    });
    $('#addSiteBtn').addEventListener('click', openAddSite);
    $('#emptyAddBtn').addEventListener('click', openAddSite);

    renderAll();
    if (currentSite() && S.module !== '_all') loadFiles();
  }

  document.addEventListener('DOMContentLoaded', init);
})();
