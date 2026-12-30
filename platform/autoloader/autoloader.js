/* Ph5veAutoloader - clean-room implementation for the Ph5ve project.
 *
 * Runs inside the HenKatio jailbreak page (after the chain), sequentially
 * loads the ELF payloads listed in its config from the same origin, and
 * hands each one to a dispatch primitive. A failing payload is logged and
 * never stops the remaining ones. No modules/imports; plain browser JS.
 *
 * Architecture note: config-driven list + per-payload delays after the
 * jailbreak, in the same spirit as public autoloader projects. Original
 * code, written for Ph5ve. Theme: cyan #21d9f3, pink #ff2d91,
 * background #070b16, text #eaf3ff.
 */
(function () {
  'use strict';

  var LOG_ID = 'ph5ve-autoload-log';
  var FETCH_TIMEOUT_MS = 15000;
  var DISPATCH_TIMEOUT_MS = 15000;

  var config = null;
  var running = false;
  var stopped = false;
  var pendingTimer = null;
  var finishRun = null; // resolve() of the promise returned by start()

  function pad2(n) { return (n < 10 ? '0' : '') + n; }
  function pad3(n) { return (n < 10 ? '00' : (n < 100 ? '0' : '')) + n; }

  function nowStamp() {
    var d = new Date();
    return pad2(d.getHours()) + ':' + pad2(d.getMinutes()) + ':' +
      pad2(d.getSeconds()) + '.' + pad3(d.getMilliseconds());
  }

  function ensureLogEl() {
    if (typeof document === 'undefined' || !document.getElementById) return null;
    var el = document.getElementById(LOG_ID);
    if (el) return el;
    el = document.createElement('pre');
    el.id = LOG_ID;
    el.setAttribute('aria-label', 'Ph5ve autoloader log');
    el.style.cssText =
      'margin:12px auto;max-width:900px;padding:10px 12px;overflow:auto;' +
      'max-height:40vh;background:#070b16;color:#eaf3ff;' +
      'border:1px solid #21d9f3;border-left:4px solid #ff2d91;border-radius:8px;' +
      'font:12px/1.5 ui-monospace,Consolas,monospace;white-space:pre-wrap;';
    var host = document.body || document.documentElement;
    if (host) host.appendChild(el);
    return el;
  }

  function log(message) {
    var line = '[' + nowStamp() + '] [Ph5veAutoload] ' + message;
    if (typeof console !== 'undefined' && console.log) console.log(line);
    var el = ensureLogEl();
    if (el) {
      el.textContent += line + '\n';
      el.scrollTop = el.scrollHeight;
    }
  }

  function wait(ms) {
    return new Promise(function (resolve) {
      if (!ms || ms <= 0) { resolve(); return; }
      pendingTimer = setTimeout(function () {
        pendingTimer = null;
        resolve();
      }, ms);
    });
  }

  function withTimeout(promise, ms, label) {
    var timer = null;
    var timeout = new Promise(function (resolve, reject) {
      timer = setTimeout(function () {
        reject(new Error(label + ' timeout after ' + ms + ' ms'));
      }, ms);
    });
    return Promise.race([promise, timeout]).then(function (value) {
      if (timer) clearTimeout(timer);
      return value;
    }, function (err) {
      if (timer) clearTimeout(timer);
      throw err;
    });
  }

  function payloadUrl(entry) {
    var file = String(entry.file || '');
    // Absolute URL, file: URI or absolute path are used as given (same-origin
    // enforcement is documented in the README: the page only fetches URLs
    // that the browser allows from its own origin).
    if (/^(https?:)?\/\//i.test(file) || /^file:/i.test(file) || file.charAt(0) === '/') {
      return file;
    }
    return file; // relative to the jailbreak page URL
  }

  function fetchPayload(entry) {
    var url = payloadUrl(entry);
    log('fetching ' + entry.name + ' <- ' + url);
    var request = fetch(url, { method: 'GET', credentials: 'same-origin' })
      .then(function (response) {
        if (!response || !response.ok) {
          throw new Error('HTTP ' + (response ? response.status : 'no response') +
            ' for ' + url);
        }
        if (response.arrayBuffer) return response.arrayBuffer();
        return response.text().then(function (text) {
          return text;
        });
      })
      .then(function (buffer) {
        var size = (buffer && typeof buffer.byteLength === 'number') ?
          buffer.byteLength : String(buffer || '').length;
        log('fetched ' + entry.name + ' (' + size + ' bytes)');
        return buffer;
      });
    var timeoutMs = entry.timeoutMs > 0 ? entry.timeoutMs : FETCH_TIMEOUT_MS;
    return withTimeout(request, timeoutMs, 'fetch ' + entry.name);
  }

  /*
   * TODO(validate-on-console): payload dispatch primitive NOT confirmed.
   *
   * The HenKatio page currently only fetches elfldr.elf itself (XHR in
   * src/native/boot.js); no page-level API to hand an arbitrary ELF to the
   * running elfldr is exposed/confirmed in this codebase, so this function
   * deliberately invents nothing. On hardware, wire ONE confirmed path here,
   * e.g. the elfldr URI handoff used by other autoloaders, and remove this
   * TODO. Until then, an integrator may optionally provide
   * window.__ph5veDispatchPayload(entry, buffer), which is used if present.
   */
  function dispatchPayload(entry, buffer) {
    if (typeof window !== 'undefined' &&
        typeof window.__ph5veDispatchPayload === 'function') {
      var result = window.__ph5veDispatchPayload(entry, buffer);
      return withTimeout(Promise.resolve(result), DISPATCH_TIMEOUT_MS,
        'dispatch ' + entry.name);
    }
    return Promise.reject(new Error(
      'dispatch primitive not confirmed - TODO(validate-on-console) in dispatchPayload()'));
  }

  function finishRunOnce() {
    running = false;
    window.__ph5veAutoloadDone = true;
    if (finishRun) {
      var done = finishRun;
      finishRun = null;
      done();
    }
  }

  function runFrom(index) {
    if (stopped) {
      log('stopped by Ph5veAutoloader.stop()');
      finishRunOnce();
      return;
    }
    var list = config.payloads;
    if (index >= list.length) {
      log('all payloads processed (' + list.length + ')');
      finishRunOnce();
      return;
    }
    var entry = list[index];
    var delayMs = (typeof entry.delayMs === 'number' && entry.delayMs >= 0) ?
      entry.delayMs : (config.delayMs || 0);

    wait(delayMs).then(function () {
      if (stopped) { runFrom(index); return; }
      return fetchPayload(entry)
        .then(function (buffer) { return dispatchPayload(entry, buffer); })
        .then(function () {
          log('OK ' + entry.name);
        })
        .catch(function (err) {
          // One payload failing must never stop the rest of the list.
          log('FAIL ' + entry.name + ': ' + (err && err.message ? err.message : err));
        });
    }).then(function () {
      runFrom(index + 1);
    }, function (err) {
      log('FAIL ' + entry.name + ': ' + (err && err.message ? err.message : err));
      runFrom(index + 1);
    });
  }

  function init(cfg) {
    config = {
      enabled: true,
      delayMs: 1000,
      payloads: []
    };
    if (cfg && typeof cfg === 'object') {
      if (typeof cfg.enabled === 'boolean') config.enabled = cfg.enabled;
      if (typeof cfg.delayMs === 'number' && cfg.delayMs >= 0) config.delayMs = cfg.delayMs;
      if (cfg.payloads && typeof cfg.payloads.length === 'number') {
        for (var i = 0; i < cfg.payloads.length; i++) {
          var p = cfg.payloads[i];
          if (!p || !p.file) {
            log('init: skipping payload entry without file at index ' + i);
            continue;
          }
          config.payloads.push({
            name: p.name ? String(p.name) : String(p.file),
            file: String(p.file),
            delayMs: (typeof p.delayMs === 'number' && p.delayMs >= 0) ? p.delayMs : undefined,
            timeoutMs: (typeof p.timeoutMs === 'number' && p.timeoutMs > 0) ? p.timeoutMs : undefined
          });
        }
      }
    }
    window.__ph5veAutoloadDone = false;
    log('init: enabled=' + config.enabled + ', delayMs=' + config.delayMs +
      ', payloads=' + config.payloads.length);
    return config;
  }

  function start() {
    if (!config) {
      log('start() called before init() - nothing to do');
      return Promise.resolve(false);
    }
    if (config.enabled === false) {
      log('disabled in config - skipping');
      window.__ph5veAutoloadDone = true;
      return Promise.resolve(false);
    }
    if (running) {
      log('start() ignored: already running');
      return Promise.resolve(false);
    }
    ensureLogEl();
    stopped = false;
    running = true;
    window.__ph5veAutoloadDone = false;
    log('start: ' + config.payloads.length + ' payload(s), sequential');
    var done = new Promise(function (resolve) { finishRun = resolve; });
    runFrom(0);
    return done.then(function () { return true; });
  }

  function stop() {
    stopped = true;
    if (pendingTimer) {
      clearTimeout(pendingTimer);
      pendingTimer = null;
    }
    log('stop() requested');
  }

  window.Ph5veAutoloader = {
    init: init,
    start: start,
    stop: stop
  };
})();
