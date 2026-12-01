(function () {
    "use strict";

    var form = document.querySelector("[data-register-form]");
    if (!form) { return; }

    var wrap = form.querySelector("[data-children]");
    var counter = form.querySelector("[data-child-count]");
    var addBtn = form.querySelector("[data-add-child]");
    var tpl = document.getElementById("child-template");
    var MAX = 6;

    // Indexes only grow: removed blocks leave gaps, the server skips missing ones.
    var next = wrap.querySelectorAll("[data-child]").length;

    function refresh() {
        var blocks = wrap.querySelectorAll("[data-child]");
        blocks.forEach(function (b, i) {
            b.querySelector("[data-child-num]").textContent = String(i + 1);
            var rm = b.querySelector("[data-remove-child]");
            if (rm) { rm.hidden = blocks.length === 1; }
        });
        counter.value = String(next);
        addBtn.disabled = blocks.length >= MAX;
    }

    addBtn.addEventListener("click", function () {
        if (wrap.querySelectorAll("[data-child]").length >= MAX) { return; }
        var html = tpl.innerHTML.split("__i__").join(String(next)).split("__n__").join(String(next + 1));
        var holder = document.createElement("div");
        holder.innerHTML = html;
        var block = holder.querySelector("[data-child]");
        wrap.appendChild(block);
        next++;
        refresh();
        var first = block.querySelector("input");
        if (first) { first.focus(); }
    });

    wrap.addEventListener("click", function (e) {
        var rm = e.target.closest("[data-remove-child]");
        if (!rm) { return; }
        var block = rm.closest("[data-child]");
        if (block && wrap.querySelectorAll("[data-child]").length > 1) {
            block.remove();
            refresh();
        }
    });

    refresh();
})();
