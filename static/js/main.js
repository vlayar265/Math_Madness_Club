(function () {
    "use strict";

    // Mobile menu
    var toggle = document.querySelector(".nav-toggle");
    var nav = document.getElementById("site-nav");
    if (toggle && nav) {
        toggle.addEventListener("click", function () {
            var open = nav.classList.toggle("is-open");
            toggle.setAttribute("aria-expanded", open ? "true" : "false");
        });
    }

    // Schedule filter by direction
    var filters = document.querySelector("[data-filters]");
    var list = document.querySelector("[data-class-list]");
    if (filters && list) {
        var empty = document.querySelector("[data-empty]");
        filters.addEventListener("click", function (e) {
            var btn = e.target.closest("[data-filter-dir]");
            if (!btn) { return; }
            var dir = btn.getAttribute("data-filter-dir");
            filters.querySelectorAll(".chip").forEach(function (c) { c.classList.remove("is-on"); });
            btn.classList.add("is-on");
            var shown = 0;
            list.querySelectorAll("[data-dir]").forEach(function (row) {
                var match = dir === "all" || row.getAttribute("data-dir") === dir;
                row.hidden = !match;
                if (match) { shown++; }
            });
            if (empty) { empty.hidden = shown !== 0; }
        });
    }

    // Confirm dialogs for destructive admin forms (CSP forbids inline handlers)
    document.querySelectorAll("form[data-confirm]").forEach(function (f) {
        f.addEventListener("submit", function (e) {
            if (!window.confirm(f.getAttribute("data-confirm"))) { e.preventDefault(); }
        });
    });
})();
