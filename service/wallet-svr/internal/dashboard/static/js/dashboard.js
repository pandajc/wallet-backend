(function() {
  var eventLog = document.getElementById('event-log');
  if (!eventLog) return;

  var maxEvents = 100;
  var emptyMsg = null;
  var walletSvrOnline = true;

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
    walletSvrOnline = online;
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

  function appendEvent(evt) {
    // scan progress event - update scan panel instead of event log
    if (evt.tx_type === 'scan_progress') {
      updateScanProgress(evt);
      return;
    }

    hideEmpty();

    var line = document.createElement('div');
    line.className = 'event-line';

    var statusClass = evt.status === 'success' ? 'success' : 'failed';
    var statusText = evt.status === 'success' ? 'OK' : 'FAIL';

    line.innerHTML =
      '<span class="time">' + formatTime(evt.timestamp) + '</span>' +
      '<span class="tx-type">[' + escapeHtml(evt.tx_type) + ']</span>' +
      '<span class="action">[' + escapeHtml(evt.action) + ']</span>' +
      '<span class="from">' + escapeHtml(evt.from) + '</span>' +
      '<span class="arrow">-></span>' +
      '<span class="to">' + escapeHtml(evt.to) + '</span>' +
      '<span class="amount">' + escapeHtml(evt.amount) + '</span>' +
      '<span class="token">' + escapeHtml(evt.token) + '</span>' +
      '<span class="' + statusClass + '">' + statusText + '</span>';

    eventLog.insertBefore(line, eventLog.firstChild);

    while (eventLog.children.length > maxEvents) {
      eventLog.removeChild(eventLog.lastChild);
    }
  }

  function updateScanProgress(evt) {
    var scannedEl = document.getElementById('scan-scanned');
    var latestEl = document.getElementById('scan-latest');
    var progressEl = document.getElementById('scan-progress');
    if (scannedEl) scannedEl.textContent = evt.scanned_block;
    if (latestEl) latestEl.textContent = evt.latest_block;
    if (progressEl) progressEl.style.width = evt.progress.toFixed(1) + '%';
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

  // Hook into htmx to detect API failures
  document.body.addEventListener('htmx:afterRequest', function(evt) {
    if (evt.detail.xhr.status === 0 || evt.detail.xhr.status >= 500) {
      updateWalletSvrStatus(false);
    }
  });

  // 初始检查是否为空
  if (eventLog.children.length === 0) {
    showEmpty();
  }

  connectSSE();
})();
