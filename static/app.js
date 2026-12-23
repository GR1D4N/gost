(function () {
  "use strict";

  const $ = (id) => document.getElementById(id);

  const state = {
    topics: [],
    topic: "mixed",
    size: 10,
    infinite: false,
    tasks: [],
    index: 0,
    results: [],
    current: null,
    sessionStart: 0,
    taskStart: 0,
    timerId: null,
    attempts: 0,
    failedChecks: 0,
    totalChecks: 0,
    solved: false,
    checking: false,
    finished: false,
    endedEarly: false,
    loading: false,
    sessionId: "",
    clientKey: "",
    pingTimer: null,
    closing: false,
    freeMode: false,
    draft: "",
    answer: "",
    choices: [],
  };

  const FREE_STARTER = 'package main\n\nimport "fmt"\n\nfunc main() {\n\tfmt.Println("hello, gopher")\n}\n';

  let editor = null;
  let toastTimer = null;

  const els = {
    screens: {
      start: $("screenStart"),
      train: $("screenTrain"),
      results: $("screenResults"),
    },
    brandBtn: $("brandBtn"),
    freeModeBtn: $("freeModeBtn"),
    runBtn: $("runBtn"),
    editorPane: $("editorPane"),
    answerPane: $("answerPane"),
    answerTab: $("answerTab"),
    answerField: $("answerField"),
    snippetWrap: $("snippetWrap"),
    taskSnippet: $("taskSnippet"),
    topicCount: $("topicCount"),
    topNote: $("topNote"),
    trainMeta: $("trainMeta"),
    metaTopic: $("metaTopic"),
    metaCount: $("metaCount"),
    progress: $("progress"),
    progressBar: $("progressBar"),
    timerPill: $("timerPill"),
    timerValue: $("timerValue"),
    finishBtn: $("finishBtn"),
    sizeOptions: $("sizeOptions"),
    topicGrid: $("topicGrid"),
    summaryTopic: $("summaryTopic"),
    summaryMeta: $("summaryMeta"),
    startBtn: $("startBtn"),
    taskTag: $("taskTag"),
    taskDiff: $("taskDiff"),
    taskPrompt: $("taskPrompt"),
    taskReqs: $("taskReqs"),
    code: $("code"),
    highlight: $("highlight"),
    gutterInner: $("gutterInner"),
    cursorPos: $("cursorPos"),
    checkBtn: $("checkBtn"),
    skipBtn: $("skipBtn"),
    nextBtn: $("nextBtn"),
    feedback: $("feedback"),
    resultsEyebrow: $("resultsEyebrow"),
    resultsTitle: $("resultsTitle"),
    resultsSubtitle: $("resultsSubtitle"),
    statGrid: $("statGrid"),
    taskChart: $("taskChart"),
    resultDetails: $("resultDetails"),
    againBtn: $("againBtn"),
    menuBtn: $("menuBtn"),
    finishDialog: $("finishDialog"),
    finishDialogText: $("finishDialogText"),
    cancelFinish: $("cancelFinish"),
    confirmFinish: $("confirmFinish"),
    toast: $("toast"),
  };

  // ---------- helpers ----------

  function hideTopNote() {
    if (els.topNote) els.topNote.classList.add("hidden");
  }

  function showTopNote(text) {
    if (!els.topNote) return;
    els.topNote.classList.remove("hidden");
    if (text != null) els.topNote.textContent = text;
  }

  function escapeHtml(s) {
    return String(s == null ? "" : s)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;")
      .replace(/'/g, "&#39;");
  }

  function formatInline(s) {
    return escapeHtml(s)
      .replace(/`([^`]+)`/g, "<code>$1</code>")
      .replace(/\n/g, "<br>");
  }

  function plainText(s) {
    return String(s || "").replace(/`/g, "").replace(/\n/g, " ");
  }

  function formatClock(ms) {
    const total = Math.max(0, Math.round((ms || 0) / 1000));
    const m = Math.floor(total / 60);
    const s = total % 60;
    return String(m).padStart(2, "0") + ":" + String(s).padStart(2, "0");
  }

  function formatDuration(ms) {
    if (!isFinite(ms) || ms < 0) return "—";
    if (ms < 1000) return (ms / 1000).toFixed(1).replace(".", ",") + " с";
    const total = Math.round(ms / 1000);
    if (total < 60) return total + " с";
    const m = Math.floor(total / 60);
    const s = total % 60;
    return m + " мин" + (s ? " " + s + " с" : "");
  }

  function average(nums) {
    if (!nums.length) return 0;
    return nums.reduce((a, b) => a + b, 0) / nums.length;
  }

  function median(nums) {
    if (!nums.length) return 0;
    const sorted = nums.slice().sort((a, b) => a - b);
    const mid = Math.floor(sorted.length / 2);
    return sorted.length % 2 ? sorted[mid] : (sorted[mid - 1] + sorted[mid]) / 2;
  }

  function showScreen(name) {
    Object.entries(els.screens).forEach(([key, el]) => {
      el.classList.toggle("hidden", key !== name);
    });
    window.scrollTo(0, 0);
  }

  function toast(message) {
    els.toast.textContent = message;
    els.toast.classList.remove("hidden");
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => els.toast.classList.add("hidden"), 3600);
  }

  const CLIENT_STORAGE_KEY = "gost.clientKey";
  const SESSION_STORAGE_KEY = "gost.sessionId";

  function storageGet(store, key) {
    try {
      return store.getItem(key) || "";
    } catch (e) {
      return "";
    }
  }

  function storageSet(store, key, value) {
    try {
      store.setItem(key, value);
    } catch (e) {}
  }

  function storageRemove(store, key) {
    try {
      store.removeItem(key);
    } catch (e) {}
  }

  const TRAINING_STORAGE_KEY = "gost.training.v2";
  let saveDraftTimer = null;

  // Снапшот тренировки: перезагрузка страницы больше не теряет прогресс
  // и черновик кода. Билеты заданий внутри заданий привязаны к сессии,
  // а её ID детерминирован (clientKey + IP), поэтому после перезагрузки
  // сессия пересоздаётся с тем же ID и билеты остаются валидны.
  function saveTrainingState() {
    try {
      if (!state.tasks.length || state.finished || state.freeMode) return;
      const snap = {
        v: 2,
        topic: state.topic,
        size: state.size,
        infinite: state.infinite,
        tasks: state.tasks,
        index: state.index,
        results: state.results,
        totalChecks: state.totalChecks,
        attempts: state.attempts,
        failedChecks: state.failedChecks,
        elapsedMs: Math.max(0, performance.now() - state.taskStart),
        draft: editor ? editor.getValue() : state.draft || "",
        answer: state.answer || "",
        choices: Array.isArray(state.choices) ? state.choices : [],
        savedAt: Date.now(),
      };
      window.localStorage.setItem(TRAINING_STORAGE_KEY, JSON.stringify(snap));
    } catch (e) {}
  }

  function clearTrainingState() {
    try {
      window.localStorage.removeItem(TRAINING_STORAGE_KEY);
    } catch (e) {}
  }

  function loadTrainingSnapshot() {
    try {
      const raw = window.localStorage.getItem(TRAINING_STORAGE_KEY);
      if (!raw) return null;
      const snap = JSON.parse(raw);
      if (!snap || snap.v !== 2 || !Array.isArray(snap.tasks) || !snap.tasks.length) return null;
      if (Date.now() - (snap.savedAt || 0) > 24 * 3600 * 1000) return null;
      return snap;
    } catch (e) {
      return null;
    }
  }

  async function restoreTrainingState() {
    const snap = loadTrainingSnapshot();
    if (!snap) return false;
    if (!state.topics.some((t) => t.id === snap.topic)) {
      clearTrainingState();
      return false;
    }
    state.topic = snap.topic;
    state.size = snap.size || 10;
    state.infinite = !!snap.infinite;
    state.tasks = snap.tasks;
    state.index = Math.min(snap.index || 0, snap.tasks.length - 1);
    state.results = Array.isArray(snap.results) ? snap.results : [];
    state.totalChecks = snap.totalChecks || 0;
    state.finished = false;
    state.freeMode = false;
    state.solved = false;
    state.checking = false;
    state.sessionStart = performance.now() - (snap.elapsedMs || 0);

    els.screens.train.classList.remove("free-mode");
    els.runBtn.classList.add("hidden");
    showScreen("train");
    els.trainMeta.classList.remove("hidden");
    els.trainMeta.classList.toggle("infinite", state.infinite);
    els.timerPill.classList.remove("hidden");
    els.finishBtn.classList.remove("hidden");
    els.finishBtn.textContent = state.infinite ? "Завершить" : "Закончить тренировку";
    els.progress.classList.toggle("hidden", state.infinite);
    hideTopNote();

    await loadTask(state.index, {
      restoreElapsedMs: snap.elapsedMs || 0,
      draft: typeof snap.draft === "string" ? snap.draft : "",
      answer: typeof snap.answer === "string" ? snap.answer : "",
      choices: Array.isArray(snap.choices) ? snap.choices : [],
      attempts: snap.attempts || 0,
      failedChecks: snap.failedChecks || 0,
    });
    return true;
  }

  function randomClientKey() {
    if (window.crypto && typeof window.crypto.randomUUID === "function") {
      return window.crypto.randomUUID();
    }
    const bytes = new Uint8Array(32);
    if (window.crypto && typeof window.crypto.getRandomValues === "function") {
      window.crypto.getRandomValues(bytes);
      return Array.from(bytes, (b) => b.toString(16).padStart(2, "0")).join("");
    }
    return "client-" + Date.now() + "-" + Math.random().toString(36).slice(2);
  }

  async function api(path, options, retried) {
    const opts = Object.assign({}, options || {});
    const headers = Object.assign({}, opts.headers || {});
    if (state.sessionId) headers["X-Gost-Session"] = state.sessionId;
    if (state.clientKey) headers["X-Gost-Client"] = state.clientKey;
    opts.headers = headers;

    const res = await fetch(path, opts);
    let data = {};
    try {
      data = await res.json();
    } catch (e) {
      data = {};
    }

    // Signed sessions can expire or be signed by an older deployment after a
    // Vercel cold start. Recreate once and retry the original request.
    if (res.status === 401 && !retried && path !== "/api/session") {
      try {
        await ensureSession();
        return await api(path, options, true);
      } catch (e) {}
    }

    if (!res.ok) {
      throw new Error(data.error || "Сервер вернул ошибку " + res.status);
    }
    return data;
  }

  function saveSessionToken(token) {
    if (!token || state.closing) return;
    state.sessionId = token;
    storageSet(window.sessionStorage, SESSION_STORAGE_KEY, token);
  }

  async function ensureSession() {
    let clientKey = storageGet(window.localStorage, CLIENT_STORAGE_KEY);
    if (!clientKey) {
      clientKey = randomClientKey();
      storageSet(window.localStorage, CLIENT_STORAGE_KEY, clientKey);
    }
    const sessionId = storageGet(window.sessionStorage, SESSION_STORAGE_KEY);
    state.clientKey = clientKey;

    const data = await api("/api/session", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ clientKey: clientKey, sessionId: sessionId }),
    });

    state.sessionId = data.sessionId || "";
    state.clientKey = data.clientKey || clientKey;
    storageSet(window.localStorage, CLIENT_STORAGE_KEY, state.clientKey);
    storageSet(window.sessionStorage, SESSION_STORAGE_KEY, state.sessionId);

    if (state.pingTimer) clearInterval(state.pingTimer);
    state.pingTimer = setInterval(pingSession, 30000);
  }

  async function pingSession() {
    if (!state.sessionId) return;
    try {
      const data = await api("/api/session/ping", { method: "POST" });
      saveSessionToken(data.sessionId);
    } catch (e) {}
  }

  function closeSession() {
    if (!state.sessionId) return;
    state.closing = true;
    const body = JSON.stringify({ sessionId: state.sessionId, clientKey: state.clientKey });
    const sessionId = state.sessionId;
    state.sessionId = "";
    storageRemove(window.sessionStorage, SESSION_STORAGE_KEY);
    if (state.pingTimer) {
      clearInterval(state.pingTimer);
      state.pingTimer = null;
    }

    try {
      if (navigator.sendBeacon) {
        navigator.sendBeacon("/api/session/close", new Blob([body], { type: "application/json" }));
        return;
      }
    } catch (e) {}

    // Best-effort fallback for browsers without sendBeacon. Server TTL is authoritative.
    try {
      fetch("/api/session/close", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "X-Gost-Session": sessionId,
          "X-Gost-Client": state.clientKey,
        },
        body: body,
        keepalive: true,
      });
    } catch (e) {}
  }

  // ---------- start screen ----------

  function renderTopics() {
    const html = state.topics
      .map((t) => {
        const isMixed = t.id === "mixed";
        const selected = t.id === state.topic;
        const check = '<span class="topic-check" aria-hidden="true">✓</span>';
        return (
          '<button type="button" class="topic-card' +
          (selected ? " selected" : "") +
          '" data-id="' +
          escapeHtml(t.id) +
          '" aria-pressed="' +
          (selected ? "true" : "false") +
          '">' +
          '<div class="topic-top"><span class="tag">' +
          escapeHtml(t.tag) +
          "</span>" +
          (isMixed ? "" : check) +
          "</div>" +
          '<div class="topic-body"><span class="topic-title">' +
          escapeHtml(t.title) +
          '</span><span class="topic-desc">' +
          escapeHtml(t.description) +
          "</span></div>" +
          (isMixed ? check : "") +
          "</button>"
        );
      })
      .join("");
    els.topicGrid.innerHTML = html;
  }

  function selectedTopic() {
    return state.topics.find((t) => t.id === state.topic) || { id: "mixed", title: "Общая тренировка" };
  }

  function updateSummary() {
    const t = selectedTopic();
    els.summaryTopic.textContent = t.title;
    els.summaryMeta.textContent = state.infinite
      ? "Бесконечная тренировка"
      : state.size + " " + plural(state.size, "задание", "задания", "заданий");
    els.topicGrid.querySelectorAll(".topic-card").forEach((card) => {
      const active = card.dataset.id === state.topic;
      card.classList.toggle("selected", active);
      card.setAttribute("aria-pressed", active ? "true" : "false");
    });
  }

  function plural(n, one, few, many) {
    const mod10 = n % 10;
    const mod100 = n % 100;
    if (mod10 === 1 && mod100 !== 11) return one;
    if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return few;
    return many;
  }

  async function startSession(topicId) {
    if (state.loading) return;
    state.loading = true;
    const initialText = els.startBtn.innerHTML;
    els.startBtn.disabled = true;
    els.startBtn.textContent = "Готовлю задания…";

    try {
      const size = state.infinite ? 1 : state.size;
      const data = await api(
        "/api/session?topic=" + encodeURIComponent(topicId) + "&size=" + size
      );
      if (!data.tasks || !data.tasks.length) {
        throw new Error("Сервер не вернул задания");
      }

      saveSessionToken(data.sessionId);
      state.topic = topicId;
      state.tasks = data.tasks;
      state.index = 0;
      state.results = [];
      state.totalChecks = 0;
      state.finished = false;
      state.endedEarly = false;
      state.solved = false;
      state.checking = false;
      state.current = null;
      state.freeMode = false;
      state.sessionStart = performance.now();

      els.screens.train.classList.remove("free-mode");
      els.runBtn.classList.add("hidden");
      showScreen("train");
      els.trainMeta.classList.remove("hidden");
      els.trainMeta.classList.toggle("infinite", state.infinite);
      els.timerPill.classList.remove("hidden");
      els.finishBtn.classList.remove("hidden");
      els.finishBtn.textContent = state.infinite ? "Завершить" : "Закончить тренировку";
      els.progress.classList.toggle("hidden", state.infinite);
      hideTopNote();
      els.timerValue.textContent = "00:00";
      els.progressBar.style.width = "0%";

      await loadTask(0);
    } catch (err) {
      toast("Не удалось начать тренировку: " + err.message);
    } finally {
      state.loading = false;
      els.startBtn.disabled = false;
      els.startBtn.innerHTML = initialText;
    }
  }

  // ---------- free editor ----------

  function enterFreeMode() {
    clearTrainingState();
    stopTimer();
    state.freeMode = true;
    state.finished = false;
    state.tasks = [];
    state.results = [];
    state.current = null;
    state.solved = false;
    state.checking = false;
    state.attempts = 0;
    state.failedChecks = 0;

    els.screens.train.classList.add("free-mode");
    els.trainMeta.classList.add("hidden");
    els.timerPill.classList.add("hidden");
    els.progress.classList.add("hidden");
    els.finishBtn.classList.remove("hidden");
    els.finishBtn.textContent = "В меню";
    els.checkBtn.classList.add("hidden");
    els.skipBtn.classList.add("hidden");
    els.nextBtn.classList.add("hidden");
    els.runBtn.classList.remove("hidden");
    els.runBtn.disabled = false;
    els.runBtn.innerHTML = 'Запустить <span class="key-hint">⌘↵</span>';
    els.feedback.className = "feedback hidden";
    els.feedback.innerHTML = "";
    hideTopNote();

    showScreen("train");
    els.editorPane.classList.remove("hidden");
    els.answerPane.classList.add("hidden");
    els.answerField.innerHTML = "";
    editor.setReadOnly(false);
    editor.setValue(FREE_STARTER);
    editor.focus();
  }

  async function runFreeCode() {
    if (!state.freeMode || state.checking) return;
    const code = editor.getValue();
    if (!code.trim()) {
      showFeedback("error", "Пустой код", ["Напиши программу и попробуй снова."]);
      editor.focus();
      return;
    }

    state.checking = true;
    els.runBtn.disabled = true;
    els.runBtn.textContent = "Запускаю…";
    editor.setReadOnly(true);

    try {
      const data = await api("/api/run", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ code: code }),
      });
      showRunResult(data);
    } catch (err) {
      showFeedback("error", "Ошибка запуска", [err.message]);
    } finally {
      state.checking = false;
      els.runBtn.disabled = false;
      els.runBtn.innerHTML = 'Запустить <span class="key-hint">⌘↵</span>';
      editor.setReadOnly(false);
      editor.focus();
    }
  }

  function showRunResult(data) {
    const ok = !!data.ok;
    const unavailable = data.status === "unavailable";
    els.feedback.className = "feedback " + (ok ? "success" : "error");

    let html =
      '<div class="feedback-title"><span aria-hidden="true">' +
      (ok ? "✓" : "!") +
      "</span><span>" +
      (ok ? "Программа выполнилась" : unavailable ? "Сервис запуска недоступен" : "Ошибка выполнения") +
      "</span></div>";

    const output = String(data.output || "");
    if (output.trim()) {
      html += '<pre class="output-pre">' + escapeHtml(output) + "</pre>";
    }

    const errors = Array.isArray(data.errors) ? data.errors : [];
    if (errors.length) {
      html += "<ul>" + errors.map((e) => "<li>" + formatInline(e) + "</li>").join("") + "</ul>";
    }

    if (!output.trim() && !errors.length) {
      html += '<div class="feedback-meta">Программа завершилась без вывода.</div>';
    }
    if (typeof data.durationMs === "number") {
      html += '<div class="feedback-meta">Запуск: ' + formatDuration(data.durationMs) + "</div>";
    }

    els.feedback.innerHTML = html;
    els.feedback.classList.remove("hidden");
  }

  // ---------- training ----------

  function startTimer() {
    stopTimer();
    state.taskStart = performance.now();
    els.timerValue.textContent = "00:00";
    state.timerId = setInterval(() => {
      els.timerValue.textContent = formatClock(performance.now() - state.taskStart);
    }, 250);
  }

  function stopTimer() {
    if (state.timerId) {
      clearInterval(state.timerId);
      state.timerId = null;
    }
  }

  function updateProgress() {
    if (state.infinite) {
      const completed = state.results.filter((r) => r.status === "done").length;
      els.metaCount.textContent = "Пройдено " + completed + " " + plural(completed, "задание", "задания", "заданий");
      els.progress.classList.add("hidden");
      els.progressBar.style.width = "0%";
      return;
    }

    const total = state.tasks.length || 1;
    const pct = Math.min(100, (state.results.length / total) * 100);
    els.progress.classList.remove("hidden");
    els.progressBar.style.width = pct + "%";
  }

  function renderDifficulty(level) {
    const dots = [1, 2, 3]
      .map((i) => "<i class=\"" + (i <= level ? "on" : "") + "\"></i>")
      .join("");
    els.taskDiff.innerHTML = dots;
    els.taskDiff.title = "Сложность: " + level + " из 3";
  }

  function taskType(task) {
    return (task && task.type) || "code";
  }

  function scheduleTrainingSave() {
    if (saveDraftTimer) clearTimeout(saveDraftTimer);
    saveDraftTimer = setTimeout(saveTrainingState, 300);
  }

  function selectedChoices() {
    if (!els.answerField) return [];
    return Array.from(
      els.answerField.querySelectorAll('input[type="checkbox"]:checked, input[type="radio"]:checked')
    )
      .map((el) => parseInt(el.value, 10))
      .filter((n) => Number.isInteger(n));
  }

  function setAnswerDisabled(disabled) {
    if (!els.answerField) return;
    els.answerField.querySelectorAll("input").forEach((el) => {
      el.disabled = disabled;
    });
  }

  function focusAnswer() {
    const input = document.getElementById("answerInput");
    if (input) {
      input.focus();
      return;
    }
    const option = els.answerField.querySelector("input");
    if (option) option.focus();
  }

  function renderAnswerPane(task) {
    const type = taskType(task);
    const snippet = task.snippet || "";
    els.taskSnippet.innerHTML =
      typeof window.highlightGo === "function" ? window.highlightGo(snippet) : escapeHtml(snippet);
    els.snippetWrap.classList.toggle("hidden", !snippet);
    els.answerTab.textContent = type === "quiz" ? "Выбери ответ" : "Свободный ответ";

    if (type === "quiz") {
      const multiple = !!task.multiple;
      const selected = new Set(state.choices || []);
      const options = Array.isArray(task.options) ? task.options : [];
      const inputType = multiple ? "checkbox" : "radio";
      els.answerField.innerHTML =
        '<div class="quiz-options" role="' +
        (multiple ? "group" : "radiogroup") +
        '" aria-label="Варианты ответа">' +
        options
          .map((option, index) => {
            const id = "quizOption" + index;
            const checked = selected.has(index) ? " checked" : "";
            return (
              '<label class="quiz-option" for="' +
              id +
              '"><input type="' +
              inputType +
              '" id="' +
              id +
              '" name="quizOption" value="' +
              index +
              '"' +
              checked +
              '><span class="quiz-mark" aria-hidden="true"></span><span class="quiz-text">' +
              formatInline(option) +
              "</span></label>"
            );
          })
          .join("") +
        "</div>";
      if (multiple) {
        const hint = document.createElement("div");
        hint.className = "answer-hint";
        hint.textContent = "Можно выбрать несколько вариантов.";
        els.answerField.appendChild(hint);
      }
    } else {
      els.answerField.innerHTML =
        '<div class="answer-hint">Введи ответ:</div><div class="answer-input-wrap"><input type="text" id="answerInput" class="answer-input" ' +
        'autocomplete="off" autocapitalize="off" autocorrect="off" spellcheck="false" ' +
        'maxlength="1024" placeholder="' +
        escapeHtml(task.placeholder || "Введи ответ") +
        '" value="' +
        escapeHtml(state.answer || "") +
        '"></div>';
    }
  }

  async function loadTask(index, opts) {
    opts = opts || {};
    if (index >= state.tasks.length) {
      if (state.infinite) {
        let appended = false;
        try {
          appended = await appendInfiniteTask();
        } catch (err) {
          toast("Не удалось подготовить следующее задание: " + err.message);
          return;
        }
        if (!appended) {
          toast("Сервер не вернул следующее задание");
          return;
        }
      } else {
        finishSession(false);
        return;
      }
    }

    state.index = index;
    state.current = state.tasks[index];
    state.solved = false;
    state.checking = false;
    state.attempts = opts.attempts || 0;
    state.failedChecks = opts.failedChecks || 0;

    const task = state.current;
    const topic = selectedTopic();

    els.metaTopic.textContent = topic.id === "mixed" ? task.topicTitle : topic.title;
    if (!state.infinite) {
      els.metaCount.textContent = "Задание " + (index + 1) + " из " + state.tasks.length;
    }
    els.taskTag.textContent = task.topicTag;
    renderDifficulty(task.difficulty || 2);
    els.taskPrompt.innerHTML = formatInline(task.prompt);
    els.taskReqs.innerHTML = (task.requirements || [])
      .map((r) => "<li>" + formatInline(r) + "</li>")
      .join("");

    els.feedback.classList.add("hidden");
    els.feedback.className = "feedback hidden";
    els.checkBtn.classList.remove("hidden");
    els.checkBtn.disabled = false;
    els.checkBtn.textContent = "Проверить";
    els.skipBtn.classList.remove("hidden");
    els.skipBtn.disabled = false;
    els.nextBtn.classList.add("hidden");

    const type = taskType(task);
    if (type === "code") {
      els.editorPane.classList.remove("hidden");
      els.answerPane.classList.add("hidden");
      editor.setReadOnly(false);
      editor.setValue(typeof opts.draft === "string" && opts.draft ? opts.draft : task.starter || "package main\n\n");
      editor.focus();
    } else {
      state.answer = typeof opts.answer === "string" ? opts.answer : "";
      state.choices = Array.isArray(opts.choices) ? opts.choices.slice() : [];
      els.editorPane.classList.add("hidden");
      els.answerPane.classList.remove("hidden");
      renderAnswerPane(task);
      focusAnswer();
    }
    startTimer();
    if (opts.restoreElapsedMs) {
      state.taskStart = performance.now() - opts.restoreElapsedMs;
      els.timerValue.textContent = formatClock(opts.restoreElapsedMs);
    }
    updateProgress();
    saveTrainingState();
  }

  function currentElapsed() {
    return Math.max(0, performance.now() - state.taskStart);
  }

  function recordResult(status) {
    const task = state.current;
    if (!task) return;
    const timeMs = currentElapsed();
    state.results.push({
      index: state.index,
      prompt: task.prompt,
      topic: task.topic,
      topicTitle: task.topicTitle,
      topicTag: task.topicTag,
      difficulty: task.difficulty,
      status: status,
      timeMs: timeMs,
      attempts: state.attempts,
      failedChecks: state.failedChecks,
      firstTry: status === "done" && state.failedChecks === 0,
    });
  }

  async function checkAnswer() {
    if (state.freeMode) {
      await runFreeCode();
      return;
    }
    if (state.checking) return;
    if (state.solved) {
      await goNext();
      return;
    }
    const task = state.current;
    if (!task) return;
    const type = taskType(task);
    const payload = {
      topic: task.topic,
      seed: task.seed,
      ticket: task.ticket || "",
    };

    if (type === "code") {
      const code = editor.getValue();
      if (!code.trim()) {
        showFeedback("error", "Пустой код", ["Напиши решение в редакторе и попробуй снова."]);
        editor.focus();
        return;
      }
      payload.code = code;
    } else if (type === "quiz") {
      const choices = selectedChoices();
      if (!choices.length) {
        showFeedback(
          "error",
          "Ответ не выбран",
          [task.multiple ? "Отметь хотя бы один вариант." : "Выбери один из вариантов."]
        );
        focusAnswer();
        return;
      }
      payload.selected = choices;
    } else {
      const input = document.getElementById("answerInput");
      const answer = input ? input.value : "";
      if (!answer.trim()) {
        showFeedback("error", "Пустой ответ", ["Напиши ответ и попробуй снова."]);
        if (input) input.focus();
        return;
      }
      payload.answer = answer;
    }

    state.checking = true;
    state.attempts += 1;
    state.totalChecks += 1;
    els.checkBtn.disabled = true;
    els.checkBtn.textContent = "Проверяю…";
    els.skipBtn.disabled = true;
    if (type === "code") editor.setReadOnly(true);
    else setAnswerDisabled(true);

    const unlock = () => {
      if (type === "code") {
        editor.setReadOnly(false);
        editor.focus();
      } else {
        setAnswerDisabled(false);
        focusAnswer();
      }
    };

    try {
      const data = await api("/api/check", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
      });

      if (data.ok) {
        state.solved = true;
        stopTimer();
        const elapsed = currentElapsed();
        els.timerValue.textContent = formatClock(elapsed);
        recordResult("done");
        updateProgress();

        const first = state.failedChecks === 0;
        const meta =
          "Время: " +
          formatDuration(elapsed) +
          " · " +
          (state.attempts === 1
            ? "с первой попытки"
            : "попыток: " + state.attempts) +
          (typeof data.durationMs === "number" ? " · проверка " + formatDuration(data.durationMs) : "");
        const details = data.explanation ? [data.explanation] : [];

        showFeedback(
          "success",
          first ? "Верно. Задание засчитано." : "Верно. Задание засчитано.",
          details,
          meta
        );

        els.checkBtn.classList.add("hidden");
        els.skipBtn.classList.add("hidden");
        els.nextBtn.classList.remove("hidden");
        if (type !== "code") setAnswerDisabled(true);
        els.nextBtn.focus();
      } else if (data.status === "unavailable") {
        // Сбой инфраструктуры — не ошибка студента: не штрафуем попытку.
        state.totalChecks = Math.max(0, state.totalChecks - 1);
        state.attempts = Math.max(0, state.attempts - 1);
        const errors = Array.isArray(data.errors) && data.errors.length ? data.errors : ["Сервис проверки временно недоступен. Попробуй ещё раз через минуту."];
        showFeedback("error", "Сервис проверки недоступен", errors, "Это не ошибка решения — попытка не засчитана.");
        els.checkBtn.disabled = false;
        els.checkBtn.textContent = "Повторить проверку";
        els.skipBtn.disabled = false;
        unlock();
        saveTrainingState();
      } else {
        state.failedChecks += 1;
        const errors = Array.isArray(data.errors) && data.errors.length ? data.errors : ["Проверка не прошла."];
        showFeedback("error", "Пока не сходится", errors, "Проверка занимает время — оно идёт в таймер задания.");
        els.checkBtn.disabled = false;
        els.checkBtn.textContent = "Проверить ещё";
        els.skipBtn.disabled = false;
        unlock();
        saveTrainingState();
      }
    } catch (err) {
      showFeedback("error", "Ошибка проверки", [err.message]);
      els.checkBtn.disabled = false;
      els.checkBtn.textContent = "Проверить";
      els.skipBtn.disabled = false;
      unlock();
    } finally {
      state.checking = false;
      if (!state.solved) {
        els.checkBtn.disabled = false;
        els.checkBtn.textContent = state.failedChecks ? "Проверить ещё" : "Проверить";
      }
    }
  }

  async function appendInfiniteTask() {
    const data = await api(
      "/api/session?topic=" + encodeURIComponent(state.topic) + "&size=1"
    );
    const task = data.tasks && data.tasks[0];
    if (!task) return false;
    saveSessionToken(data.sessionId);
    state.tasks.push(task);
    return true;
  }

  async function goNext() {
    if (!state.solved) return;
    await loadTask(state.index + 1);
  }

  async function skipTask() {
    if (state.freeMode || state.checking) return;
    stopTimer();
    recordResult("skipped");
    updateProgress();
    await loadTask(state.index + 1);
  }

  function showFeedback(type, title, items, meta) {
    els.feedback.className = "feedback " + type;
    let html =
      '<div class="feedback-title"><span aria-hidden="true">' +
      (type === "success" ? "✓" : "!") +
      "</span><span>" +
      escapeHtml(title) +
      "</span></div>";
    if (items && items.length) {
      html +=
        '<ul class="' +
        (type === "success" ? "feedback-plain" : "") +
        '">' +
        items.map((item) => "<li>" + formatInline(item) + "</li>").join("") +
        "</ul>";
    }
    if (meta) html += '<div class="feedback-meta">' + escapeHtml(meta) + "</div>";
    els.feedback.innerHTML = html;
    els.feedback.classList.remove("hidden");
  }

  // ---------- finish / results ----------

  function openFinishDialog() {
    if (!state.infinite && state.results.length >= state.tasks.length) {
      finishSession(false);
      return;
    }

    let text;
    if (state.infinite) {
      text = state.solved
        ? "Текущее задание уже засчитано. Статистика по выполненным заданиям сохранится."
        : "Текущее задание не будет засчитано. Статистика по уже выполненным заданиям сохранится.";
    } else {
      const remaining = state.tasks.length - state.results.length;
      if (state.solved) {
        text =
          "Текущее задание уже засчитано. Ещё " +
          remaining +
          " " +
          plural(remaining, "задание не попадёт", "задания не попадут", "заданий не попадут") +
          " в статистику.";
      } else {
        text =
          "Текущее задание не будет засчитано. Ещё " +
          remaining +
          " " +
          plural(remaining, "задание останется", "задания останутся", "заданий останутся") +
          " без результата.";
      }
    }
    els.finishDialogText.textContent = text;
    els.confirmFinish.textContent = state.infinite ? "Завершить" : "Закончить";
    if (typeof els.finishDialog.showModal === "function") {
      els.finishDialog.showModal();
    } else if (window.confirm(text)) {
      finishSession(true);
    }
  }

  function finishSession(early) {
    if (state.finished) return;
    state.finished = true;
    clearTrainingState();
    state.endedEarly = !!early;
    stopTimer();

    els.trainMeta.classList.add("hidden");
    els.timerPill.classList.add("hidden");
    els.finishBtn.classList.add("hidden");
    showTopNote("локальная практика · без регистрации");

    renderResults();
    showScreen("results");
  }

  function renderResults() {
    const results = state.results;
    const total = state.infinite ? results.length : state.tasks.length;
    const completed = results.filter((r) => r.status === "done");
    const skipped = results.filter((r) => r.status === "skipped");
    const times = completed.map((r) => r.timeMs);
    const avg = average(times);
    const med = median(times);
    const firstTry = completed.filter((r) => r.firstTry).length;
    const firstTryPct = completed.length ? Math.round((firstTry / completed.length) * 100) : 0;
    const totalTime = results.reduce((sum, r) => sum + r.timeMs, 0);
    const fastest = times.length ? Math.min.apply(null, times) : 0;
    const slowest = times.length ? Math.max.apply(null, times) : 0;
    const unrecorded = state.infinite ? 0 : total - results.length;
    const topic = selectedTopic();

    els.resultsEyebrow.textContent = state.infinite
      ? "сессия завершена"
      : state.endedEarly
        ? "сессия завершена досрочно"
        : "сессия завершена";

    if (completed.length === total && total > 0) {
      els.resultsTitle.textContent = "Все задания выполнены.";
    } else if (completed.length === 0) {
      els.resultsTitle.textContent = "Сессия завершена.";
    } else {
      els.resultsTitle.textContent = "Тренировка завершена.";
    }

    const parts = ["Раздел «" + topic.title + "»"];
    if (results.length === 0) {
      parts.push("не было выполнено ни одного задания");
    } else if (completed.length === total) {
      parts.push("все " + total + " " + plural(total, "задание", "задания", "заданий") + " пройдены");
    } else {
      parts.push("выполнено " + completed.length + " из " + total);
    }
    if (skipped.length) parts.push(skipped.length + " " + plural(skipped.length, "пропущено", "пропущено", "пропущено"));
    if (unrecorded > 0) parts.push(unrecorded + " без результата");
    els.resultsSubtitle.textContent =
      parts
        .map((p, i) => (i === 0 ? p : p.charAt(0).toUpperCase() + p.slice(1)))
        .join(". ") + ".";

    const statCards = [
      {
        label: "Выполнено",
        value: completed.length + " <small>/ " + total + "</small>",
        sub: completed.length === total && total > 0 ? "вся сессия закрыта" : completed.length + " " + plural(completed.length, "задание", "задания", "заданий") + " засчитано",
        accent: true,
      },
      {
        label: "Среднее время",
        value: times.length ? formatDuration(avg) : "—",
        sub: times.length ? "на выполненное задание" : "нет выполненных заданий",
      },
      {
        label: "С первой попытки",
        value: completed.length ? firstTryPct + "<small>%</small>" : "—",
        sub: completed.length ? firstTry + " из " + completed.length : "нужно решить хотя бы одно",
      },
      {
        label: "Всего времени",
        value: formatDuration(totalTime),
        sub: state.totalChecks + " " + plural(state.totalChecks, "проверка", "проверки", "проверок"),
      },
    ];

    els.statGrid.innerHTML = statCards
      .map(
        (c) =>
          '<div class="stat-card' +
          (c.accent ? " accent" : "") +
          '"><span class="stat-label">' +
          escapeHtml(c.label) +
          '</span><span class="stat-value">' +
          c.value +
          '</span><span class="stat-sub">' +
          escapeHtml(c.sub) +
          "</span></div>"
      )
      .join("");

    if (!results.length) {
      els.taskChart.innerHTML = '<div class="chart-empty">Пока нет заданий с результатом. В следующий раз получится лучше.</div>';
    } else {
      const maxTime = Math.max(1, slowest);
      els.taskChart.innerHTML = results
        .map((r) => {
          const pct = Math.max(4, Math.round((r.timeMs / maxTime) * 100));
          const skippedClass = r.status === "skipped" ? " skipped" : "";
          return (
            '<div class="chart-row' +
            skippedClass +
            '"><span class="chart-num">' +
            String(r.index + 1).padStart(2, "0") +
            '</span><div class="chart-main"><div class="chart-label" title="' +
            escapeHtml(plainText(r.prompt)) +
            '">' +
            escapeHtml(plainText(r.prompt)) +
            '</div><div class="chart-track"><div class="chart-fill" style="width:' +
            pct +
            '%"></div></div></div><span class="chart-time">' +
            (r.status === "skipped" ? "пропуск" : formatClock(r.timeMs)) +
            "</span></div>"
          );
        })
        .join("");
    }

    const details = [
      ["Раздел", topic.title, ""],
      ["Заданий с результатом", results.length + " из " + total, ""],
      ["Пропущено", String(skipped.length), skipped.length ? "bad" : ""],
      ["Без результата", String(unrecorded), unrecorded ? "bad" : "good"],
      ["Проверок", String(state.totalChecks), ""],
      ["Медиана времени", times.length ? formatDuration(med) : "—", ""],
      ["Самое быстрое", times.length ? formatDuration(fastest) : "—", "good"],
      ["Самое долгое", times.length ? formatDuration(slowest) : "—", ""],
      [
        "Темп",
        times.length && totalTime > 0
          ? (completed.length / (totalTime / 60000)).toFixed(1).replace(".", ",") + " / мин"
          : "—",
        "",
      ],
    ];

    els.resultDetails.innerHTML = details
      .map(
        ([label, value, cls]) =>
          '<div class="detail-row"><span>' +
          escapeHtml(label) +
          '</span><span class="' +
          cls +
          '">' +
          escapeHtml(value) +
          "</span></div>"
      )
      .join("");
  }

  function showStart() {
    clearTrainingState();
    stopTimer();
    state.finished = true;
    state.freeMode = false;
    state.tasks = [];
    state.results = [];
    state.current = null;
    els.screens.train.classList.remove("free-mode");
    els.runBtn.classList.add("hidden");
    els.runBtn.disabled = false;
    els.runBtn.innerHTML = 'Запустить <span class="key-hint">⌘↵</span>';
    els.editorPane.classList.remove("hidden");
    els.answerPane.classList.add("hidden");
    els.checkBtn.classList.remove("hidden");
    els.skipBtn.classList.remove("hidden");
    els.nextBtn.classList.add("hidden");
    els.feedback.className = "feedback hidden";
    els.feedback.innerHTML = "";
    els.trainMeta.classList.add("hidden");
    els.trainMeta.classList.remove("infinite");
    els.timerPill.classList.add("hidden");
    els.finishBtn.classList.add("hidden");
    els.finishBtn.textContent = "Закончить тренировку";
    els.confirmFinish.textContent = "Закончить";
    els.progress.classList.remove("hidden");
    showTopNote("локальная практика · без регистрации");
    showScreen("start");
    updateSummary();
  }

  async function copyToClipboard(text) {
    try {
      if (navigator.clipboard && window.isSecureContext) {
        await navigator.clipboard.writeText(text);
        return;
      }
    } catch (e) {}

    const ta = document.createElement("textarea");
    ta.value = text;
    ta.setAttribute("readonly", "");
    ta.style.position = "fixed";
    ta.style.top = "-9999px";
    document.body.appendChild(ta);
    ta.select();
    try {
      document.execCommand("copy");
    } catch (e) {}
    ta.remove();
  }

  // ---------- events ----------

  function bindEvents() {
    document.addEventListener("click", (e) => {
      const target = e.target;
      if (!(target instanceof Element)) return;
      const code = target.closest(".task-pane code");
      if (!code) return;
      e.preventDefault();
      copyToClipboard(code.textContent || "");
    });

    els.topicGrid.addEventListener("click", (e) => {
      const card = e.target.closest(".topic-card");
      if (!card) return;
      state.topic = card.dataset.id;
      updateSummary();
    });

    els.answerField.addEventListener("input", (e) => {
      const input = e.target.closest("#answerInput");
      if (!input) return;
      state.answer = input.value;
      scheduleTrainingSave();
    });

    els.answerField.addEventListener("change", (e) => {
      const input = e.target.closest('input[type="checkbox"], input[type="radio"]');
      if (!input) return;
      state.choices = selectedChoices();
      scheduleTrainingSave();
    });

    els.answerField.addEventListener("keydown", (e) => {
      if (e.key !== "Enter" || !e.target.closest("#answerInput")) return;
      e.preventDefault();
      if (!state.checking && !els.finishDialog.open) checkAnswer();
    });

    els.sizeOptions.addEventListener("click", (e) => {
      const btn = e.target.closest("button[data-size]");
      if (!btn) return;
      state.infinite = btn.dataset.size === "infinite";
      if (!state.infinite) {
        state.size = parseInt(btn.dataset.size, 10) || 10;
      }
      els.sizeOptions.querySelectorAll("button").forEach((b) => {
        b.classList.toggle("active", b === btn);
      });
      updateSummary();
    });

    els.startBtn.addEventListener("click", () => startSession(state.topic));
    els.freeModeBtn.addEventListener("click", enterFreeMode);
    els.checkBtn.addEventListener("click", checkAnswer);
    els.skipBtn.addEventListener("click", skipTask);
    els.nextBtn.addEventListener("click", goNext);
    els.runBtn.addEventListener("click", runFreeCode);
    els.finishBtn.addEventListener("click", () => {
      if (state.freeMode) showStart();
      else openFinishDialog();
    });

    els.cancelFinish.addEventListener("click", () => els.finishDialog.close());
    els.confirmFinish.addEventListener("click", () => {
      els.finishDialog.close();
      finishSession(true);
    });

    els.finishDialog.addEventListener("click", (e) => {
      if (e.target === els.finishDialog) els.finishDialog.close();
    });

    els.againBtn.addEventListener("click", () => startSession(state.topic));
    els.menuBtn.addEventListener("click", showStart);

    els.brandBtn.addEventListener("click", () => {
      if (state.freeMode) {
        showStart();
      } else if (!els.screens.train.classList.contains("hidden")) {
        openFinishDialog();
      } else if (!els.screens.results.classList.contains("hidden")) {
        showStart();
      } else {
        window.scrollTo({ top: 0, behavior: "smooth" });
      }
    });

    document.addEventListener("keydown", (e) => {
      if ((e.metaKey || e.ctrlKey) && e.key === "Enter") {
        if (!els.screens.train.classList.contains("hidden") && !els.finishDialog.open) {
          e.preventDefault();
          if (state.freeMode) runFreeCode();
          else if (state.solved) goNext();
          else checkAnswer();
        }
        return;
      }

      if (
        e.key === "Enter" &&
        !e.metaKey &&
        !e.ctrlKey &&
        !e.altKey &&
        !els.screens.start.classList.contains("hidden") &&
        document.activeElement === document.body
      ) {
        e.preventDefault();
        startSession(state.topic);
      }
    });

    window.addEventListener("beforeunload", (e) => {
      if (
        !els.screens.train.classList.contains("hidden") &&
        state.tasks.length &&
        state.results.length < state.tasks.length
      ) {
        e.preventDefault();
        e.returnValue = "";
      }
    });

    document.addEventListener("visibilitychange", () => {
      if (document.visibilityState === "visible") pingSession();
    });

    window.addEventListener("pagehide", (e) => {
      // BFCache can restore the same tab; do not destroy its session in that case.
      if (e.persisted) return;
      closeSession();
    });
  }

  // ---------- init ----------

  async function init() {
    editor = new CodeEditor({
      textarea: els.code,
      highlight: els.highlight,
      gutter: els.gutterInner,
      onChange: (value) => {
        state.draft = value;
        if (saveDraftTimer) clearTimeout(saveDraftTimer);
        saveDraftTimer = setTimeout(saveTrainingState, 300);
      },
      onCursor: (line, col) => {
        els.cursorPos.textContent = "Ln " + line + ", Col " + col;
      },
      onSubmit: async () => {
        if (state.freeMode) await runFreeCode();
        else if (state.solved) await goNext();
        else await checkAnswer();
      },
      onSkip: () => {
        if (state.freeMode) return;
        if (els.screens.train.classList.contains("hidden") || els.finishDialog.open) return;
        if (state.solved || state.checking) return;
        skipTask();
      },
    });
    editor.setValue("package main\n\n");

    bindEvents();

    try {
      await ensureSession();
      const data = await api("/api/topics");
      state.topics = data.topics || [];
      if (!state.topics.length) throw new Error("пустой список тем");
      renderTopics();
      if (els.topicCount) {
        const count = state.topics.filter((t) => t.id !== "mixed").length;
        els.topicCount.textContent = count + " " + plural(count, "тема", "темы", "тем") + " + общая тренировка";
      }
      updateSummary();
      await restoreTrainingState();
    } catch (err) {
      toast("Не удалось загрузить темы: " + err.message);
    }
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", init);
  } else {
    init();
  }
})();
