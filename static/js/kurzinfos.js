(function(){
  var form = document.getElementById('kurz-form');
  var obj = document.getElementById('card-preview');
  var loading = document.getElementById('pdf-preview-loading');
  var openBtn = document.getElementById('pdf-open-btn');
  var refreshBtn = document.getElementById('pdf-refresh-btn');
  var modeInput = document.getElementById('print_mode');
  var tmplInput = document.getElementById('template_id');
  var gridColor = document.getElementById('template-grid-color');
  var gridBw = document.getElementById('template-grid-bw');
  var modeLabel = document.getElementById('template-mode-label');
  var timer;
  var lastUrl;
  var pending;
  var checkPreview = document.getElementById('check-preview');
  var checkContrast = document.getElementById('check-contrast');
  var checkTarget = document.getElementById('check-target');

  function markCheck(node, done){
    if (!node) return;
    node.textContent = done ? '✓' : '•';
    node.classList.toggle('on', done);
  }
  function updateReadiness(previewReady){
    markCheck(checkPreview, previewReady);
    // The preview endpoint only returns a PDF after the server-side QR contrast check.
    markCheck(checkContrast, previewReady);
    markCheck(checkTarget, form.dataset.published === 'true');
  }

  function activeGrid(){
    return modeInput.value === 'bw' ? gridBw : gridColor;
  }
  function setMode(mode){
    modeInput.value = mode === 'bw' ? 'bw' : 'color';
    document.querySelectorAll('.mode-chip').forEach(function(btn){
      btn.classList.toggle('is-selected', btn.getAttribute('data-mode') === modeInput.value);
    });
    var showColor = modeInput.value === 'color';
    gridColor.hidden = !showColor;
    gridBw.hidden = showColor;
    gridColor.classList.toggle('is-hidden', !showColor);
    gridBw.classList.toggle('is-hidden', showColor);
    modeLabel.textContent = showColor ? '(Farbe)' : '(SW)';
    var sel = activeGrid().querySelector('.template-card.is-selected') || activeGrid().querySelector('.template-card');
    if (sel) selectTemplate(sel.getAttribute('data-template'));
  }
  function selectTemplate(id){
    if (!id) return;
    tmplInput.value = id;
    document.querySelectorAll('#kurz-form .template-card').forEach(function(card){
      var on = card.getAttribute('data-template') === id;
      card.classList.toggle('is-selected', on);
      card.setAttribute('aria-checked', on ? 'true' : 'false');
    });
  }
  var profileBlob;
  var profilePromise;
  function profileLogoNeeded(){
    return form.dataset.profileLogoConvert === 'true' && form.elements.qr_logo_mode.value === 'photo';
  }
  function prepareProfileLogo(){
    if (!profileLogoNeeded()) return Promise.resolve();
    if (!profilePromise) {
      profilePromise = fetch('/app/media/photo', {credentials:'same-origin'})
        .then(function(r){ if (!r.ok) throw new Error('Profilfoto konnte nicht geladen werden.'); return r.blob(); })
        .then(createImageBitmap)
        .then(function(image){
          var side = Math.min(image.width, image.height);
          var canvas = document.createElement('canvas');
          canvas.width = canvas.height = Math.min(side, 192);
          canvas.getContext('2d').drawImage(image, (image.width-side)/2, (image.height-side)/2, side, side, 0, 0, canvas.width, canvas.height);
          image.close();
          return new Promise(function(resolve, reject){
            canvas.toBlob(function(blob){
              if (!blob) { reject(new Error('Profilfoto konnte nicht konvertiert werden.')); return; }
              profileBlob = blob;
              resolve();
            }, 'image/png');
          });
        }).catch(function(err){ profilePromise = null; throw err; });
    }
    return profilePromise;
  }
  form.addEventListener('formdata', function(event){
    if (profileLogoNeeded() && profileBlob) event.formData.set('qr_profile_photo', profileBlob, 'profilfoto.png');
  });
  form.addEventListener('submit', function(event){
    if (!profileLogoNeeded() || profileBlob) return;
    event.preventDefault();
    var submitter = event.submitter;
    prepareProfileLogo().then(function(){ form.requestSubmit(submitter || undefined); })
      .catch(function(err){ if (loading) { loading.hidden = false; loading.textContent = err.message; } });
  });

  async function refresh(){
    updateReadiness(false);
    if (loading) { loading.hidden = false; loading.textContent = 'PDF-Vorschau wird erstellt…'; }
    if (pending) pending.abort();
    var controller = new AbortController();
    pending = controller;
    try { await prepareProfileLogo(); }
    catch (err) {
      if (pending === controller && loading) loading.textContent = err.message;
      return;
    }
    if (pending !== controller) return;
    var body = new FormData(form);
    body.delete('title');
    body.delete('quantity');
    fetch('/app/kurzinfos/preview', {
      method: 'POST',
      body: body,
      credentials: 'same-origin',
      signal: controller.signal
    })
      .then(function(r){
        if (!r.ok) return r.text().then(function(message){ throw new Error(message.trim()); });
        return r.blob();
      })
      .then(function(b){
        if (pending !== controller) return;
        if (loading) loading.hidden = true;
        if (lastUrl) URL.revokeObjectURL(lastUrl);
        lastUrl = URL.createObjectURL(b);
        // Set both the DOM property and attribute. This avoids browser-specific
        // differences in how <object> reloads a newly created blob URL.
        obj.data = lastUrl;
        obj.setAttribute('data', lastUrl);
        if (openBtn) {
          openBtn.href = lastUrl;
          openBtn.hidden = false;
        }
        updateReadiness(true);
      })
      .catch(function(err){
        if (err.name !== 'AbortError' && loading && pending === controller) {
          loading.textContent = (err.message || 'Vorschau konnte nicht erstellt werden.') + ' Bitte erneut versuchen.';
          loading.hidden = false;
        }
      });
  }
  function schedule(){ clearTimeout(timer); timer = setTimeout(refresh, 280); }

  document.querySelectorAll('.mode-chip').forEach(function(btn){
    btn.addEventListener('click', function(){
      setMode(btn.getAttribute('data-mode'));
      schedule();
    });
  });
  document.querySelectorAll('#kurz-form .template-card').forEach(function(card){
    card.addEventListener('click', function(){
      selectTemplate(card.getAttribute('data-template'));
      schedule();
    });
  });
  form.addEventListener('change', schedule);
  form.addEventListener('input', function(e){ if (e.target.type === 'color') schedule(); });
  if (refreshBtn) refreshBtn.addEventListener('click', refresh);
  var logoMode = form.elements.qr_logo_mode;
  var logoInput = form.elements.qr_logo;
  var gradient = form.elements.qr_gradient;
  function refreshDesignInputs(){
    form.elements.qr_gradient_end.disabled = !gradient.checked;
    logoInput.disabled = logoMode.value !== 'upload';
  }
  form.addEventListener('change', refreshDesignInputs);
  document.getElementById('reset-qr-design').onclick = function(){
    form.elements.qr_fg.value = '#000000';
    form.elements.qr_bg.value = '#ffffff';
    gradient.checked = false;
    form.elements.qr_gradient_end.value = '#233d60';
    ['module', 'frame', 'center'].forEach(function(part){ form.elements['qr_' + part].value = 'square'; });
    logoMode.value = 'none';
    logoInput.value = '';
    refreshDesignInputs();
    schedule();
  };
  refreshDesignInputs();
  if (modeInput) setMode('color');
  refresh();
})();
