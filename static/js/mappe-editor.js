(function(){
  var form = document.getElementById('publish-form');
  var frame = document.getElementById('preview-frame');
  var wrap = document.getElementById('preview-wrap');
  var loading = document.getElementById('preview-loading');
  var badge = document.getElementById('unsaved-badge');
  var desktop = document.getElementById('prev-desktop');
  var mobile = document.getElementById('prev-mobile');
  var list = document.getElementById('section-list');
  var tmplInput = document.getElementById('template-value');
  var cards = document.querySelectorAll('#template-grid .template-card');
  var previewBusy = false;
  var previewQueued = false;

  function changed(){
    badge.hidden = false;
    list.querySelectorAll('.section-row').forEach(function(row){
      row.querySelector('.sec-up').disabled = !row.previousElementSibling;
      row.querySelector('.sec-down').disabled = !row.nextElementSibling;
    });
    refresh();
  }

  function selectTemplate(id){
    if (!id) return;
    tmplInput.value = id;
    cards.forEach(function(card){
      var on = card.getAttribute('data-template') === id;
      card.classList.toggle('is-selected', on);
      card.setAttribute('aria-checked', on ? 'true' : 'false');
    });
  }

  function refresh(){
    if (previewBusy) { previewQueued = true; return; }
    previewBusy = true;
    loading.hidden = false;
    // Use urlencoded body — Go's multipart FormData parsing was ignoring fields here.
    var body = new URLSearchParams(new FormData(form));
    fetch('/app/mappe/preview', {
      method: 'POST',
      body: body,
      credentials: 'same-origin',
      headers: { 'Content-Type': 'application/x-www-form-urlencoded;charset=UTF-8' }
    })
      .then(function(r){
        if (!r.ok) throw new Error('preview ' + r.status);
        return r.text();
      })
      .then(function(html){
        frame.srcdoc = html;
      })
      .catch(function(err){
        frame.srcdoc = '<!DOCTYPE html><html><body style="font:14px system-ui;padding:24px;color:#b00">Vorschau fehlgeschlagen: '
          + String(err && err.message || err) + '</body></html>';
      })
      .finally(function(){
        previewBusy = false;
        loading.hidden = true;
        if (previewQueued) { previewQueued = false; refresh(); }
      });
  }

  form.addEventListener('change', changed);
  document.getElementById('prev-refresh').onclick = refresh;
  function setMobile(on){
    wrap.classList.toggle('is-mobile',on);
    desktop.classList.toggle('is-active',!on);
    mobile.classList.toggle('is-active',on);
    desktop.setAttribute('aria-pressed',String(!on));
    mobile.setAttribute('aria-pressed',String(on));
  }
  desktop.onclick = function(){ setMobile(false); };
  mobile.onclick = function(){ setMobile(true); };
  document.getElementById('prev-tab').onclick = function(){
    var w = window.open('', '_blank');
    if (w) {
      w.document.open();
      w.document.write(frame.srcdoc || '<p>Vorschau laden…</p>');
      w.document.close();
    }
  };

  cards.forEach(function(card){
    card.addEventListener('click', function(){
      selectTemplate(card.getAttribute('data-template'));
      changed();
    });
  });
  // Ensure hidden field matches highlighted card on load.
  var initial = document.querySelector('#template-grid .template-card.is-selected');
  if (initial) selectTemplate(initial.getAttribute('data-template'));
  else if (cards[0]) selectTemplate(cards[0].getAttribute('data-template'));

  list.addEventListener('click', function(e){
    var row = e.target.closest('.section-row');
    if (!row) return;
    if (e.target.classList.contains('sec-up') && row.previousElementSibling) {
      list.insertBefore(row, row.previousElementSibling); changed();
    }
    if (e.target.classList.contains('sec-down') && row.nextElementSibling) {
      list.insertBefore(row.nextElementSibling, row); changed();
    }
  });
  list.querySelector('.section-row:first-child .sec-up')?.setAttribute('disabled','');
  list.querySelector('.section-row:last-child .sec-down')?.setAttribute('disabled','');
  setMobile(false);
  refresh();
})();
