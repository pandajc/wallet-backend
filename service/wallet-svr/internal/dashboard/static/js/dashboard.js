(function() {
  var eventLog = document.getElementById('event-log');
  if (!eventLog) return;

  var maxEvents = 100;
  var emptyMsg = null;

  function showEmpty() {
    if (!emptyMsg) {
      emptyMsg = document.createElement('div');
      emptyMsg.className = 'empty-events';
      emptyMsg.textContent = 'No events yet...';
      eventLog.appendChild(emptyMsg);
    }
  }

  function hideEmpty() {
    if (emptyMsg && emptyMsg.parentNode) {
      emptyMsg.parentNode.removeChild(emptyMsg);
      emptyMsg = null;
    }
  }

  function updateWalletSvrStatus(online) {
    var indicators = document.querySelectorAll('.status-indicator');
    indicators.forEach(function(ind) {
      var card = ind.closest('.status-card');
      if (card && card.textContent.includes('Wallet-SVR')) {
        ind.classList.toggle('online', online);
        ind.classList.toggle('offline', !online);
      }
    });
  }

  function formatTime(ts) {
    var d = new Date(ts);
    return d.toLocaleTimeString();
  }

  function escapeHtml(s) {
    var div = document.createElement('div');
    div.appendChild(document.createTextNode(s));
    return div.innerHTML;
  }

  // ===== Highlight animation on data change =====

  function highlightChange(el) {
    if (!el) return;
    el.classList.remove('cell-flash');
    void el.offsetWidth; // force reflow
    el.classList.add('cell-flash');
  }

  // ===== Number counter animation (odometer effect) =====

  function animateNumber(el, newVal) {
    if (!el) return;
    var oldText = el.textContent;
    var newText = String(newVal);
    if (oldText === newText) return;

    var oldNum = parseFormattedNumber(oldText);
    var newNum = parseFormattedNumber(newText);

    if (oldNum !== null && newNum !== null && Math.abs(newNum - oldNum) < 1e15) {
      animateCounter(el, oldNum, newNum, newText);
    } else {
      el.textContent = newText;
    }
    highlightChange(el);
  }

  function parseFormattedNumber(s) {
    if (!s) return null;
    var cleaned = s.replace(/,/g, '').replace(/\s/g, '');
    var n = Number(cleaned);
    return isNaN(n) ? null : n;
  }

  function animateCounter(el, from, to, finalText) {
    var duration = 400;
    var start = performance.now();
    var dotIdx = finalText.indexOf('.');
    var decimals = dotIdx >= 0 ? finalText.length - dotIdx - 1 : 0;

    function step(now) {
      var elapsed = now - start;
      var progress = Math.min(elapsed / duration, 1);
      var eased = 1 - Math.pow(1 - progress, 3);
      var current = from + (to - from) * eased;
      el.textContent = formatNumber(current, decimals);
      if (progress < 1) {
        requestAnimationFrame(step);
      } else {
        el.textContent = finalText;
      }
    }
    requestAnimationFrame(step);
  }

  function formatNumber(n, decimals) {
    if (decimals > 0) {
      return n.toFixed(decimals);
    }
    return Math.round(n).toString();
  }

  // ===== htmx: snapshot before swap, diff after =====

  var snapshots = new WeakMap();

  document.body.addEventListener('htmx:beforeSwap', function(evt) {
    var target = evt.detail.target;
    if (!target) return;
    var snap = {};
    // save table cells
    var rows = target.querySelectorAll('tr');
    rows.forEach(function(row, ri) {
      var cells = row.querySelectorAll('td');
      cells.forEach(function(cell, ci) {
        snap[ri + ':' + ci] = cell.textContent;
      });
    });
    // save status cards (for service health)
    var cards = target.querySelectorAll('.status-card');
    cards.forEach(function(card, ci) {
      snap['card:' + ci] = card.innerHTML;
    });
    snapshots.set(target, snap);
  });

  document.body.addEventListener('htmx:afterSettle', function(evt) {
    var target = evt.detail.target;
    if (!target) return;
    var snap = snapshots.get(target);
    if (!snap) return;
    // diff table cells
    var rows = target.querySelectorAll('tr');
    rows.forEach(function(row, ri) {
      var cells = row.querySelectorAll('td');
      cells.forEach(function(cell, ci) {
        var key = ri + ':' + ci;
        var oldVal = snap[key];
        if (oldVal !== undefined && cell.textContent !== oldVal) {
          var oldNum = parseFormattedNumber(oldVal);
          var newNum = parseFormattedNumber(cell.textContent);
          if (oldNum !== null && newNum !== null && Math.abs(newNum - oldNum) < 1e15) {
            animateCounter(cell, oldNum, newNum, cell.textContent);
          }
          highlightChange(cell);
        }
      });
    });
    // diff status cards
    var cards = target.querySelectorAll('.status-card');
    cards.forEach(function(card, ci) {
      var key = 'card:' + ci;
      if (snap[key] !== undefined && card.innerHTML !== snap[key]) {
        highlightChange(card);
      }
    });
    snapshots.delete(target);
  });

  // ===== SSE Events =====

  var lastEventKey = '';

  function appendEvent(evt) {
    if (evt.tx_type === 'scan_progress') {
      updateScanProgress(evt);
      return;
    }

    // dedup: skip if same as last event
    var key = (evt.tx_hash || '') + '|' + (evt.tx_type || '') + '|' + (evt.action || '') + '|' + (evt.status || '') + '|' + (evt.from || '') + '|' + (evt.to || '') + '|' + (evt.amount || '');
    if (key === lastEventKey) return;
    lastEventKey = key;

    hideEmpty();

    var line = document.createElement('div');
    line.className = 'event-line';

    var isFailed = evt.status === 'failed';
    var st = isFailed ? { cls: 'ev-failed', text: 'FAIL' } : { cls: 'ev-success', text: 'OK' };

    line.innerHTML =
      '<span class="time">' + formatTime(evt.timestamp) + '</span>' +
      '<span class="tx-type tx-' + escapeHtml(evt.tx_type) + '">' + escapeHtml(evt.tx_type) + '</span>' +
      '<span class="action act-' + escapeHtml(evt.action) + '">' + escapeHtml(evt.action) + '</span>' +
      '<span class="from">' + escapeHtml(evt.from) + '</span>' +
      '<span class="arrow">-></span>' +
      '<span class="to">' + escapeHtml(evt.to) + '</span>' +
      '<span class="amount">' + escapeHtml(evt.amount) + '</span>' +
      '<span class="token">' + escapeHtml(evt.token) + '</span>' +
      '<span class="ev-status ' + st.cls + '">' + st.text + '</span>';

    eventLog.insertBefore(line, eventLog.firstChild);

    while (eventLog.children.length > maxEvents) {
      eventLog.removeChild(eventLog.lastChild);
    }
  }

  function updateScanProgress(evt) {
    var scannedEl = document.getElementById('scan-scanned');
    var latestEl = document.getElementById('scan-latest');
    var progressEl = document.getElementById('scan-progress');

    animateNumber(scannedEl, evt.scanned_block);
    animateNumber(latestEl, evt.latest_block);

    if (progressEl) {
      progressEl.style.width = evt.progress.toFixed(1) + '%';
      if (evt.progress >= 100) {
        progressEl.classList.add('complete');
      } else {
        progressEl.classList.remove('complete');
      }
    }
  }

  function connectSSE() {
    var source = new EventSource('/api/events');
    source.onmessage = function(e) {
      try {
        var evt = JSON.parse(e.data);
        appendEvent(evt);
      } catch(err) {}
    };
    source.onerror = function() {
      source.close();
      setTimeout(connectSSE, 3000);
    };
  }

  document.body.addEventListener('htmx:afterRequest', function(evt) {
    if (evt.detail.xhr.status === 0 || evt.detail.xhr.status >= 500) {
      updateWalletSvrStatus(false);
    }
  });

  if (eventLog.children.length === 0) {
    showEmpty();
  }

  connectSSE();
})();

// ===== API Modal =====

function openApiModal() {
  document.getElementById('api-modal-overlay').style.display = 'block';
  document.getElementById('api-modal').style.display = 'block';
  if (window.chainName === 'solana') {
    document.getElementById('solana-note').classList.add('show');
  }
}

function closeApiModal() {
  document.getElementById('api-modal-overlay').style.display = 'none';
  document.getElementById('api-modal').style.display = 'none';
}

function switchTab(name) {
  var panes = document.querySelectorAll('.tab-pane');
  panes.forEach(function(p) { p.classList.remove('active'); });
  document.getElementById('tab-' + name).classList.add('active');

  var btns = document.querySelectorAll('.tab-btn');
  btns.forEach(function(b) { b.classList.remove('active'); });
  var tabMap = { withdraw: 0, apply: 1, addtoken: 2, initata: 3 };
  btns[tabMap[name]].classList.add('active');
}

document.addEventListener('keydown', function(e) {
  if (e.key === 'Escape') closeApiModal();
});

function submitApi(endpoint, body, respId) {
  var respEl = document.getElementById(respId);
  respEl.style.display = 'block';
  respEl.className = 'api-response';
  respEl.textContent = 'Sending...';

  fetch(endpoint, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body)
  })
  .then(function(r) { return r.json(); })
  .then(function(data) {
    respEl.textContent = JSON.stringify(data, null, 2);
    respEl.className = 'api-response ' + (data.code === 0 ? 'success' : 'error');
  })
  .catch(function(err) {
    respEl.textContent = 'Request failed: ' + err.message;
    respEl.className = 'api-response error';
  });
}

function submitWithdraw() {
  submitApi('/api/withdraw', {
    from: document.getElementById('wd-from').value.trim(),
    to: document.getElementById('wd-to').value.trim(),
    amount: document.getElementById('wd-amount').value.trim(),
    token: document.getElementById('wd-token').value.trim()
  }, 'resp-withdraw');
}

function submitApplyAccounts() {
  submitApi('/api/apply-accounts', {
    count: parseInt(document.getElementById('ap-count').value) || 1,
    address_type: document.getElementById('ap-type').value
  }, 'resp-apply');
}

function submitAddToken() {
  submitApi('/api/add-token', {
    token_address: document.getElementById('at-address').value.trim(),
    collect_threshold: document.getElementById('at-threshold').value.trim()
  }, 'resp-addtoken');
}

function submitInitATA() {
  var ownersText = document.getElementById('ia-owners').value.trim();
  var owners = ownersText ? ownersText.split('\n').map(function(s) { return s.trim(); }).filter(function(s) { return s.length > 0; }) : [];
  submitApi('/api/init-ata', {
    owners: owners,
    token_address: document.getElementById('ia-token').value.trim()
  }, 'resp-initata');
}
