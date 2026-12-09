(function () {
  try {
    var t = localStorage.getItem("bp-theme");
    if (t === "light" || t === "dark") document.documentElement.setAttribute("data-theme", t);
  } catch (e) {}

  var legalTitles = { impressum: "Impressum", datenschutz: "Datenschutzerklärung" };

  function legalRoot() {
    return document.getElementById("legal-overlay");
  }

  function closeLegal() {
    var root = legalRoot();
    if (!root || root.hidden) return;
    root.hidden = true;
    document.body.classList.remove("legal-open");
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
    root.hidden = false;
    document.body.classList.add("legal-open");
    var closeBtn = root.querySelector(".legal-overlay-close");
    if (closeBtn) closeBtn.focus();
  }

  document.addEventListener("click", function (e) {
    var btn = e.target.closest("[data-theme-toggle]");
    if (btn) {
      var cur = document.documentElement.getAttribute("data-theme") === "light" ? "light" : "dark";
      var next = cur === "dark" ? "light" : "dark";
      document.documentElement.setAttribute("data-theme", next);
      try { localStorage.setItem("bp-theme", next); } catch (err) {}
      btn.textContent = next === "dark" ? "Hell" : "Dunkel";
    }
    var copy = e.target.closest("[data-copy]");
    if (copy) {
      var text = copy.getAttribute("data-copy") || "";
      if (navigator.clipboard && text) {
        navigator.clipboard.writeText(text).then(function () {
          var old = copy.textContent;
          copy.textContent = "Kopiert";
          setTimeout(function () { copy.textContent = old; }, 1200);
        });
      }
    }
    var navBtn = e.target.closest("[data-nav-toggle]");
    if (navBtn) {
      document.body.classList.toggle("nav-open");
    }
    var legalOpen = e.target.closest("[data-legal-open]");
    if (legalOpen && legalRoot()) {
      e.preventDefault();
      openLegal(legalOpen.getAttribute("data-legal-open"));
      return;
    }
    if (e.target.closest("[data-legal-close]")) {
      closeLegal();
    }
  });

  document.addEventListener("keydown", function (e) {
    if (e.key === "Escape") closeLegal();
  });

  function initQrManage() {
    var root = document.getElementById("qr-manage");
    if (!root) return;
    var queryEl = document.getElementById("qr-query");
    var filterBtns = root.querySelectorAll("[data-qr-filter]");
    var emptyFilter = root.querySelector(".qr-empty-filter");
    var filter = "all";
    var serieFilter = root.getAttribute("data-serie-filter") || "";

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

    filterBtns.forEach(function (btn) {
      btn.addEventListener("click", function () {
        filter = btn.getAttribute("data-qr-filter") || "all";
        filterBtns.forEach(function (b) {
          b.classList.toggle("is-active", b === btn);
        });
        apply();
      });
    });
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

    apply();
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", initQrManage);
  } else {
    initQrManage();
  }
})();
