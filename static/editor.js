/* Лёгкий редактор кода для Go: подсветка через <pre> + прозрачная <textarea>. */
(function () {
  "use strict";

  const KEYWORDS = new Set([
    "break", "case", "chan", "const", "continue", "default", "defer", "else",
    "fallthrough", "for", "func", "go", "goto", "if", "import", "interface",
    "map", "package", "range", "return", "select", "struct", "switch", "type", "var",
  ]);

  const TYPES = new Set([
    "bool", "byte", "complex64", "complex128", "error", "float32", "float64",
    "int", "int8", "int16", "int32", "int64", "rune", "string", "uint", "uint8",
    "uint16", "uint32", "uint64", "uintptr", "any",
  ]);

  const BUILTINS = new Set([
    "append", "cap", "clear", "close", "complex", "copy", "delete", "imag",
    "len", "make", "max", "min", "new", "panic", "print", "println", "real", "recover",
  ]);

  const CONSTS = new Set(["true", "false", "nil", "iota"]);

  function esc(s) {
    return s
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;")
      .replace(/'/g, "&#39;");
  }

  function span(cls, text) {
    return '<span class="' + cls + '">' + esc(text) + "</span>";
  }

  function isIdentStart(c) {
    return /[A-Za-z_]/.test(c);
  }

  function isIdentPart(c) {
    return /[A-Za-z0-9_]/.test(c);
  }

  function highlightGo(code) {
    let out = "";
    let i = 0;
    const n = code.length;

    while (i < n) {
      const c = code[i];
      const next = code[i + 1];

      // Комментарии
      if (c === "/" && next === "/") {
        let j = i + 2;
        while (j < n && code[j] !== "\n") j++;
        out += span("tok-com", code.slice(i, j));
        i = j;
        continue;
      }
      if (c === "/" && next === "*") {
        let j = i + 2;
        while (j < n && !(code[j] === "*" && code[j + 1] === "/")) j++;
        j = Math.min(n, j + 2);
        out += span("tok-com", code.slice(i, j));
        i = j;
        continue;
      }

      // Строки
      if (c === "`") {
        let j = i + 1;
        while (j < n && code[j] !== "`") j++;
        j = Math.min(n, j + 1);
        out += span("tok-str", code.slice(i, j));
        i = j;
        continue;
      }
      if (c === '"' || c === "'") {
        const quote = c;
        let j = i + 1;
        while (j < n) {
          if (code[j] === "\\") { j += 2; continue; }
          if (code[j] === quote) { j++; break; }
          if (code[j] === "\n") break;
          j++;
        }
        out += span("tok-str", code.slice(i, j));
        i = j;
        continue;
      }

      // Числа
      if (/[0-9]/.test(c) || (c === "." && /[0-9]/.test(next || ""))) {
        let j = i;
        if (c === "0" && /[xXbBoO]/.test(code[j + 1] || "")) {
          j += 2;
          while (j < n && /[0-9a-fA-F_]/.test(code[j])) j++;
        } else {
          while (j < n && /[0-9_]/.test(code[j])) j++;
          if (code[j] === ".") {
            j++;
            while (j < n && /[0-9_]/.test(code[j])) j++;
          }
          if (code[j] === "e" || code[j] === "E") {
            j++;
            if (code[j] === "+" || code[j] === "-") j++;
            while (j < n && /[0-9_]/.test(code[j])) j++;
          }
          if (code[j] === "i") j++;
        }
        out += span("tok-num", code.slice(i, j));
        i = j;
        continue;
      }

      // Идентификаторы
      if (isIdentStart(c)) {
        let j = i + 1;
        while (j < n && isIdentPart(code[j])) j++;
        const word = code.slice(i, j);

        if (KEYWORDS.has(word)) {
          out += span("tok-kw", word);
        } else if (TYPES.has(word)) {
          out += span("tok-type", word);
        } else if (CONSTS.has(word)) {
          out += span("tok-const", word);
        } else if (BUILTINS.has(word)) {
          out += span("tok-fn", word);
        } else {
          // Вызов функции или объявление: foo(
          let k = j;
          while (k < n && (code[k] === " " || code[k] === "\t")) k++;
          if (code[k] === "(") {
            out += span("tok-fn", word);
          } else {
            out += esc(word);
          }
        }
        i = j;
        continue;
      }

      // Операторы
      if (/[+\-*/%&|^!<>=:;,.()\[\]{}]/.test(c)) {
        if ("{}[]();,.".includes(c)) {
          out += esc(c);
        } else {
          out += span("tok-op", c);
        }
        i++;
        continue;
      }

      out += esc(c);
      i++;
    }

    if (code.endsWith("\n")) out += " ";
    return out;
  }

  class CodeEditor {
    constructor(options) {
      this.textarea = options.textarea;
      this.highlight = options.highlight;
      this.gutter = options.gutter;
      this.onChange = options.onChange || function () {};
      this.onSubmit = options.onSubmit || function () {};
      this.onSkip = options.onSkip || function () {};
      this.onCursor = options.onCursor || function () {};
      this._readOnly = false;

      this.textarea.addEventListener("input", () => this._update());
      this.textarea.addEventListener("scroll", () => this._syncScroll(), { passive: true });
      this.textarea.addEventListener("keydown", (e) => this._onKeyDown(e));
      this.textarea.addEventListener("click", () => this._updateCursor());
      this.textarea.addEventListener("keyup", () => this._updateCursor());
      this.textarea.addEventListener("select", () => this._updateCursor());
      window.addEventListener("resize", () => this._syncScroll());

      this._update();
    }

    getValue() {
      return this.textarea.value;
    }

    setValue(value) {
      this.textarea.value = value;
      this.textarea.scrollTop = 0;
      this.textarea.scrollLeft = 0;
      this._update();
    }

    setReadOnly(value) {
      this._readOnly = !!value;
      this.textarea.readOnly = this._readOnly;
    }

    focus() {
      this.textarea.focus();
    }

    _update() {
      const value = this.textarea.value;
      this.highlight.innerHTML = highlightGo(value);

      const lines = value.split("\n").length;
      if (this._lineCount !== lines) {
        this._lineCount = lines;
        let nums = "";
        for (let i = 1; i <= lines; i++) nums += i + (i < lines ? "\n" : "");
        this.gutter.textContent = nums;
      }

      this._syncScroll();
      this._updateCursor();
      this.onChange(value);
    }

    _syncScroll() {
      const top = this.textarea.scrollTop;
      this.highlight.scrollTop = top;
      this.highlight.scrollLeft = this.textarea.scrollLeft;
      this.gutter.style.transform = "translateY(" + -top + "px)";
    }

    _updateCursor() {
      const value = this.textarea.value;
      const pos = this.textarea.selectionStart;
      const before = value.slice(0, pos);
      const line = before.split("\n").length;
      const col = pos - before.lastIndexOf("\n");
      this.onCursor(line, col);
    }

    _insert(text) {
      const ta = this.textarea;
      ta.focus();
      let ok = false;
      try {
        ok = document.execCommand("insertText", false, text);
      } catch (e) {
        ok = false;
      }
      if (!ok) {
        const start = ta.selectionStart;
        const end = ta.selectionEnd;
        ta.setRangeText(text, start, end, "end");
        ta.dispatchEvent(new Event("input", { bubbles: true }));
      }
    }

    _onKeyDown(e) {
      const isEnter = e.key === "Enter" || e.key === "Return";
      if ((e.metaKey || e.ctrlKey) && isEnter) {
        e.preventDefault();
        e.stopPropagation();
        if (e.shiftKey) this.onSkip();
        else this.onSubmit();
        return;
      }

      if (this._readOnly) return;

      if (e.key === "Tab") {
        e.preventDefault();
        this._handleTab(e.shiftKey);
        return;
      }

      if (e.key === "Enter" && !e.metaKey && !e.ctrlKey && !e.altKey) {
        e.preventDefault();
        this._handleEnter();
      }
    }

    _handleEnter() {
      const ta = this.textarea;
      const start = ta.selectionStart;
      const end = ta.selectionEnd;
      const caret = start + 1;

      ta.setRangeText("\n", start, end, "end");
      ta.setSelectionRange(caret, caret);
      ta.dispatchEvent(new Event("input", { bubbles: true }));
      this._updateCursor();
    }

    _handleTab(shift) {
      const ta = this.textarea;
      const value = ta.value;
      const start = ta.selectionStart;
      const end = ta.selectionEnd;

      if (!shift && start === end) {
        this._insert("    ");
        return;
      }

      const lineStart = value.lastIndexOf("\n", start - 1) + 1;
      const lineEndIdx = value.indexOf("\n", end);
      const lineEnd = lineEndIdx === -1 ? value.length : lineEndIdx;
      const block = value.slice(lineStart, lineEnd);
      const lines = block.split("\n");
      let changed;
      if (shift) {
        changed = lines.map((l) => l.replace(/^ {1,4}|^\t/, "")).join("\n");
      } else {
        changed = lines.map((l) => "    " + l).join("\n");
      }

      ta.setSelectionRange(lineStart, lineEnd);
      this._insert(changed);
      ta.setSelectionRange(lineStart, lineStart + changed.length);
    }
  }

  window.CodeEditor = CodeEditor;
  window.highlightGo = highlightGo;
})();
