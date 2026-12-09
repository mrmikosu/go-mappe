(function () {
  function currentTheme() {
    return document.documentElement.getAttribute("data-theme") === "dark" ? "dark" : "light";
  }

  function syncThemeButtons() {
    var dark = currentTheme() === "dark";
    document.querySelectorAll("[data-theme-toggle]").forEach(function (btn) {
      btn.setAttribute("aria-pressed", String(dark));
    });
  }

  var legalTitles = { impressum: "Impressum", datenschutz: "Datenschutzerklärung" };

  function legalRoot() {
    return document.getElementById("legal-overlay");
  }

  function closeLegal() {
    var root = legalRoot();
    if (root && root.open) root.close();
  }

  function openLegal(kind) {
    var root = legalRoot();
    if (!root) return;
    var panel = kind === "datenschutz" ? "datenschutz" : "impressum";
    var title = root.querySelector("#legal-overlay-title");
    if (title) title.textContent = legalTitles[panel] || "Hinweis";
    root.querySelectorAll("[data-legal-panel]").forEach(function (el) {
      el.hidden = el.getAttribute("data-legal-panel") !== panel;
    });
    if (!root.open) root.showModal();
    document.body.classList.add("legal-open");
    var closeBtn = root.querySelector(".legal-overlay-close");
    if (closeBtn) closeBtn.focus();
  }

  var mobileNav = document.getElementById("mobile-nav");
  var navToggle = document.querySelector("[data-nav-toggle]");
  var desktopNav = matchMedia("(min-width: 1024px)");

  function setMobileNav(open, restoreFocus) {
    if (!mobileNav || !navToggle) return;
    document.body.classList.toggle("nav-open", open);
    mobileNav.hidden = !open;
    navToggle.setAttribute("aria-expanded", String(open));
    navToggle.textContent = open ? "Menü schließen" : "Menü";
    document.querySelectorAll(".app-shell > main, .app-shell > .site-footer").forEach(function (element) {
      element.inert = open;
    });
    if (open) mobileNav.querySelector("a").focus();
    if (restoreFocus) navToggle.focus();
  }

  desktopNav.addEventListener("change", function (event) {
    if (!event.matches || !document.body.classList.contains("nav-open")) return;
    setMobileNav(false);
    var current = document.querySelector(".nav-links [aria-current]");
    if (current) current.focus();
  });

  function copyText(text, btn) {
    if (!text) return;
    function feedback(copied) {
      if (!btn) return;
      if (!btn.dataset.origLabel) btn.dataset.origLabel = btn.textContent;
      btn.textContent = copied ? "Kopiert" : "Kopieren fehlgeschlagen";
      btn.classList.toggle("is-copied", copied);
      clearTimeout(btn._copyTimer);
      btn._copyTimer = setTimeout(function () {
        btn.textContent = btn.dataset.origLabel;
        btn.classList.remove("is-copied");
      }, 1500);
    }
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(text).then(function () { feedback(true); }).catch(fallbackCopy);
    } else {
      fallbackCopy();
    }
    function fallbackCopy() {
      var ta = document.createElement("textarea");
      ta.value = text;
      ta.setAttribute("readonly", "");
      ta.style.position = "fixed";
      ta.style.opacity = "0";
      document.body.appendChild(ta);
      ta.select();
      try { feedback(document.execCommand("copy")); } catch (e) { feedback(false); }
      ta.remove();
      if (btn) btn.focus();
    }
  }

  document.addEventListener("click", function (e) {
    var btn = e.target.closest("[data-theme-toggle]");
    if (btn) {
      var next = currentTheme() === "dark" ? "light" : "dark";
      document.documentElement.setAttribute("data-theme", next);
      try { localStorage.setItem("bp-theme", next); } catch (err) {}
      syncThemeButtons();
      return;
    }

    var copy = e.target.closest("[data-copy]");
    if (copy) {
      copyText(copy.getAttribute("data-copy") || "", copy);
      return;
    }

    var pwBtn = e.target.closest("[data-pw-toggle]");
    if (pwBtn) {
      var targetId = pwBtn.getAttribute("data-pw-toggle");
      var inp = targetId ? document.getElementById(targetId) : pwBtn.parentElement.querySelector("input");
      if (inp) {
        var show = inp.type === "password";
        inp.type = show ? "text" : "password";
        pwBtn.textContent = show ? "Verbergen" : "Anzeigen";
        pwBtn.setAttribute("aria-pressed", show ? "true" : "false");
      }
      return;
    }

    var navBtn = e.target.closest("[data-nav-toggle]");
    if (navBtn) {
      setMobileNav(!document.body.classList.contains("nav-open"));
      return;
    }

    if (e.target.closest(".mobile-nav a")) {
      setMobileNav(false);
    }

    var legalOpen = e.target.closest("[data-legal-open]");
    if (legalOpen && legalRoot()) {
      e.preventDefault();
      openLegal(legalOpen.getAttribute("data-legal-open"));
      return;
    }

    if (e.target === legalRoot() || e.target.closest("[data-legal-close]")) {
      closeLegal();
      return;
    }

    document.querySelectorAll("details.export-menu[open]").forEach(function (det) {
      if (!det.contains(e.target)) det.removeAttribute("open");
    });
  });

  document.addEventListener("keydown", function (e) {
    if (e.key === "Escape") {
      if (document.body.classList.contains("nav-open")) setMobileNav(false, true);
      document.querySelectorAll("details.export-menu[open]").forEach(function (det) {
        det.removeAttribute("open");
      });
    }
  });

  function initFlashBanners() {
    document.querySelectorAll(".flash").forEach(function (el) {
      if (el.querySelector(".flash-close")) return;
      var close = document.createElement("button");
      close.type = "button";
      close.className = "flash-close";
      close.setAttribute("aria-label", "Meldung schließen");
      close.textContent = "✕";
      close.addEventListener("click", function () {
        el.remove();
      });
      el.appendChild(close);
    });
  }

  function initQrManage() {
    var root = document.getElementById("qr-manage");
    if (!root) return;
    var queryEl = document.getElementById("qr-query");
    var filterBtns = root.querySelectorAll("[data-qr-filter]");
    var emptyFilter = root.querySelector(".qr-empty-filter");
    var filter = "all";
    var serieFilter = root.getAttribute("data-serie-filter") || "";

    function updateCounts() {
      var counts = { all: 0, assigned: 0, free: 0, paused: 0, lost: 0 };
      root.querySelectorAll("[data-qr-card]").forEach(function (card) {
        var status = card.getAttribute("data-status") || "active";
        var recipient = (card.getAttribute("data-recipient") || "").trim();
        var serie = card.getAttribute("data-serie") || "none";
        if (serieFilter && serie !== serieFilter) return;
        counts.all++;
        if (recipient) counts.assigned++;
        if (!recipient && status === "active") counts.free++;
        if (status === "paused") counts.paused++;
        if (status === "lost") counts.lost++;
      });
      Object.keys(counts).forEach(function (k) {
        root.querySelectorAll('[data-qr-count="' + k + '"]').forEach(function (el) {
          el.textContent = String(counts[k]);
        });
      });
    }

    function apply() {
      var q = (queryEl && queryEl.value ? queryEl.value : "").trim().toLowerCase();
      var visible = 0;
      root.querySelectorAll(".qr-group").forEach(function (group) {
        var groupVisible = 0;
        group.querySelectorAll("[data-qr-card]").forEach(function (card) {
          var status = card.getAttribute("data-status") || "active";
          var recipient = (card.getAttribute("data-recipient") || "").trim();
          var serie = card.getAttribute("data-serie") || "none";
          var show = true;
          if (serieFilter && serie !== serieFilter) show = false;
          if (filter === "assigned" && !recipient) show = false;
          if (filter === "free" && (recipient || status !== "active")) show = false;
          if (filter === "paused" && status !== "paused") show = false;
          if (filter === "lost" && status !== "lost") show = false;
          if (q) {
            var hay = [
              card.getAttribute("data-copy"),
              card.getAttribute("data-recipient"),
              card.getAttribute("data-note"),
              card.getAttribute("data-serie-title"),
              card.getAttribute("data-label"),
            ]
              .filter(Boolean)
              .join(" ")
              .toLowerCase();
            if (hay.indexOf(q) === -1) show = false;
          }
          card.hidden = !show;
          if (show) {
            groupVisible++;
            visible++;
          }
        });
        group.hidden = groupVisible === 0;
        var countEl = group.querySelector("[data-group-count]");
        if (countEl) countEl.textContent = String(groupVisible);
      });
      if (emptyFilter) emptyFilter.hidden = visible !== 0;
    }

    function syncFilters() {
      filterBtns.forEach(function (button) {
        var active = button.getAttribute("data-qr-filter") === filter;
        button.classList.toggle("is-active", active);
        button.setAttribute("aria-pressed", String(active));
      });
    }

    filterBtns.forEach(function (btn) {
      btn.addEventListener("click", function () {
        filter = btn.getAttribute("data-qr-filter") || "all";
        syncFilters();
        apply();
      });
    });
    syncFilters();
    if (queryEl) queryEl.addEventListener("input", apply);

    var csvBtn = document.getElementById("qr-csv-export");
    if (csvBtn) {
      csvBtn.addEventListener("click", function () {
        var header = ["copy_code", "serie", "status", "recipient_name", "given_at", "note", "scan_count"];
        var lines = [header.join(";")];
        root.querySelectorAll("[data-qr-card]").forEach(function (card) {
          if (card.hidden) return;
          var given = "";
          var note = card.getAttribute("data-note") || "";
          var givenInput = card.querySelector('input[name="given_at"]');
          var noteInput = card.querySelector('textarea[name="note"]');
          var recipInput = card.querySelector('input[name="recipient_name"]');
          if (givenInput) given = givenInput.value || "";
          if (noteInput) note = noteInput.value || "";
          var recip = recipInput ? recipInput.value : card.getAttribute("data-recipient") || "";
          var cells = [
            card.getAttribute("data-copy") || "",
            card.getAttribute("data-serie-title") || "",
            card.getAttribute("data-status") || "",
            recip,
            given,
            String(note).replace(/;/g, ",").replace(/\n/g, " "),
            card.getAttribute("data-scans") || "0",
          ];
          lines.push(
            cells
              .map(function (c) {
                return '"' + String(c).replace(/"/g, '""') + '"';
              })
              .join(";")
          );
        });
        var blob = new Blob([lines.join("\n")], { type: "text/csv;charset=utf-8" });
        var url = URL.createObjectURL(blob);
        var a = document.createElement("a");
        a.href = url;
        a.download = "qr-codes.csv";
        a.click();
        URL.revokeObjectURL(url);
      });
    }

    updateCounts();
    apply();
  }

  function init() {
    var dialog = legalRoot();
    if (dialog) dialog.addEventListener("close", function () { document.body.classList.remove("legal-open"); });
    document.querySelectorAll(".template-grid[role='radiogroup']").forEach(function (group) {
      var choices = Array.from(group.querySelectorAll("[role='radio']"));
      function syncTabStops() {
        choices.forEach(function (choice) { choice.tabIndex = choice.getAttribute("aria-checked") === "true" ? 0 : -1; });
        if (choices.length && !choices.some(function (choice) { return choice.tabIndex === 0; })) choices[0].tabIndex = 0;
      }
      syncTabStops();
      group.addEventListener("click", syncTabStops);
      group.addEventListener("keydown", function (event) {
        var index = choices.indexOf(event.target);
        if (index === -1) return;
        var forward = event.key === "ArrowRight" || event.key === "ArrowDown";
        var backward = event.key === "ArrowLeft" || event.key === "ArrowUp";
        if (!forward && !backward) return;
        event.preventDefault();
        var next = choices[(index + (forward ? 1 : -1) + choices.length) % choices.length];
        next.click();
        next.focus();
      });
    });
    syncThemeButtons();
    initFlashBanners();
    initQrManage();
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", init);
  } else {
    init();
  }
})();
