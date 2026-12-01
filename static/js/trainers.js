(function () {
    "use strict";

    // ---- tabs ----
    var tabs = document.querySelectorAll('[role="tab"]');
    tabs.forEach(function (tab) {
        tab.addEventListener("click", function () {
            tabs.forEach(function (t) {
                var on = t === tab;
                t.classList.toggle("is-on", on);
                t.setAttribute("aria-selected", on ? "true" : "false");
                document.getElementById(t.getAttribute("aria-controls")).hidden = !on;
            });
        });
    });

    function store(key, value) {
        try { if (value === undefined) { return localStorage.getItem(key); } localStorage.setItem(key, value); } catch (e) { /* private mode */ }
        return null;
    }

    // ---- Schulte table ----
    var grid = document.getElementById("schulte-grid");
    var sizeSel = document.getElementById("schulte-size");
    var timeEl = document.getElementById("schulte-time");
    var nextEl = document.getElementById("schulte-next");
    var bestEl = document.getElementById("schulte-best");
    var sTimer = null, sStart = 0, expected = 1, total = 25;

    function shuffle(a) {
        for (var i = a.length - 1; i > 0; i--) {
            var j = Math.floor(Math.random() * (i + 1));
            var t = a[i]; a[i] = a[j]; a[j] = t;
        }
        return a;
    }

    function showBest() {
        var b = store("mm_schulte_" + sizeSel.value);
        bestEl.textContent = b ? Number(b).toFixed(1) + " с" : "—";
    }

    function stopSchulte() { if (sTimer) { clearInterval(sTimer); sTimer = null; } }

    function newSchulte() {
        stopSchulte();
        var n = parseInt(sizeSel.value, 10);
        total = n * n;
        expected = 1;
        sStart = 0;
        timeEl.textContent = "0.0";
        nextEl.textContent = "1";
        grid.innerHTML = "";
        grid.style.gridTemplateColumns = "repeat(" + n + ", 1fr)";
        var nums = [];
        for (var i = 1; i <= total; i++) { nums.push(i); }
        shuffle(nums).forEach(function (num) {
            var b = document.createElement("button");
            b.type = "button";
            b.className = "cell";
            b.textContent = String(num);
            b.addEventListener("click", function () { pick(b, num); });
            grid.appendChild(b);
        });
        showBest();
    }

    function pick(btn, num) {
        if (num !== expected) {
            btn.classList.add("wrong");
            setTimeout(function () { btn.classList.remove("wrong"); }, 250);
            return;
        }
        if (!sStart) {
            sStart = Date.now();
            sTimer = setInterval(function () {
                timeEl.textContent = ((Date.now() - sStart) / 1000).toFixed(1);
            }, 100);
        }
        btn.classList.add("done");
        btn.disabled = true;
        expected++;
        if (expected > total) {
            stopSchulte();
            var secs = (Date.now() - sStart) / 1000;
            timeEl.textContent = secs.toFixed(1);
            nextEl.textContent = "готово!";
            var key = "mm_schulte_" + sizeSel.value;
            var best = parseFloat(store(key));
            if (!best || secs < best) { store(key, String(secs)); }
            showBest();
        } else {
            nextEl.textContent = String(expected);
        }
    }

    document.getElementById("schulte-start").addEventListener("click", newSchulte);
    sizeSel.addEventListener("change", newSchulte);
    newSchulte();

    // ---- Mixer: mental arithmetic ----
    var card = document.getElementById("mixer-card");
    var qEl = document.getElementById("mixer-question");
    var input = document.getElementById("mixer-input");
    var progEl = document.getElementById("mixer-progress");
    var resEl = document.getElementById("mixer-result");
    var mTimeEl = document.getElementById("mixer-time");
    var scoreEl = document.getElementById("mixer-score");
    var levelSel = document.getElementById("mixer-level");
    var mTimer = null, mStart = 0, idx = 0, score = 0, answer = 0;
    var ROUNDS = 10;

    function rnd(a, b) { return Math.floor(Math.random() * (b - a + 1)) + a; }

    function makeQuestion(level) {
        var ops = level === 1 ? ["+", "-"] : level === 2 ? ["+", "-", "×"] : ["+", "-", "×", "÷"];
        var op = ops[rnd(0, ops.length - 1)];
        var max = level === 1 ? 20 : level === 2 ? 60 : 120;
        var a, b;
        if (op === "+") { a = rnd(2, max); b = rnd(2, max); return [a + " + " + b, a + b]; }
        if (op === "-") { a = rnd(5, max); b = rnd(1, a); return [a + " − " + b, a - b]; }
        if (op === "×") { var m = level === 2 ? 10 : 15; a = rnd(2, m); b = rnd(2, m); return [a + " × " + b, a * b]; }
        b = rnd(2, 12); var q = rnd(2, level === 3 ? 20 : 12); return [(b * q) + " ÷ " + b, q];
    }

    function ask() {
        var q = makeQuestion(parseInt(levelSel.value, 10));
        qEl.textContent = q[0] + " = ?";
        answer = q[1];
        input.value = "";
        input.focus();
        progEl.textContent = "Приклад " + (idx + 1) + " із " + ROUNDS;
    }

    function finishMixer() {
        clearInterval(mTimer); mTimer = null;
        var secs = (Date.now() - mStart) / 1000;
        card.hidden = true;
        resEl.textContent = "Готово! Правильно " + score + " із " + ROUNDS + " за " + secs.toFixed(1) + " с.";
    }

    function submit() {
        if (input.value === "") { return; }
        if (parseInt(input.value, 10) === answer) { score++; }
        scoreEl.textContent = String(score);
        idx++;
        if (idx >= ROUNDS) { finishMixer(); } else { ask(); }
    }

    document.getElementById("mixer-start").addEventListener("click", function () {
        if (mTimer) { clearInterval(mTimer); }
        idx = 0; score = 0;
        scoreEl.textContent = "0";
        resEl.textContent = "";
        card.hidden = false;
        mStart = Date.now();
        mTimeEl.textContent = "0.0";
        mTimer = setInterval(function () { mTimeEl.textContent = ((Date.now() - mStart) / 1000).toFixed(1); }, 100);
        ask();
    });
    document.getElementById("mixer-submit").addEventListener("click", submit);
    input.addEventListener("keydown", function (e) { if (e.key === "Enter") { submit(); } });
})();
