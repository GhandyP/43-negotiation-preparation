"use strict";

const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const test = require("node:test");
const vm = require("node:vm");

const uiDir = __dirname;
const appSource = fs.readFileSync(path.join(uiDir, "assets/app.js"), "utf8");
const htmlSource = fs.readFileSync(path.join(uiDir, "index.html"), "utf8");
const emptyBrief = {
  positions: [], priorities: [], scenarios: [], questions: [],
  concessionMatrix: [], evidence: [], assumptions: []
};

class FakeElement {
  constructor(tagName, id, document) {
    this.tagName = tagName.toUpperCase();
    this.id = id || "";
    this.document = document;
    this.dataset = {};
    this.attributes = new Map();
    this.children = [];
    this.listeners = new Map();
    this.hidden = false;
    this.disabled = false;
    this.value = "";
    this._textContent = "";
    this.parentElement = null;
    this.classList = {
      values: new Set(),
      add: (...values) => values.forEach((value) => this.classList.values.add(value))
    };
  }

  get textContent() {
    return this.children.length
      ? this.children.map((child) => child.textContent).join("")
      : this._textContent;
  }

  set textContent(value) {
    this.children = [];
    this._textContent = String(value);
  }

  addEventListener(type, listener) {
    const listeners = this.listeners.get(type) || [];
    listeners.push(listener);
    this.listeners.set(type, listeners);
  }

  emit(type, details = {}) {
    const event = {
      type,
      target: details.target || this,
      currentTarget: this,
      defaultPrevented: false,
      preventDefault() { this.defaultPrevented = true; }
    };
    const results = (this.listeners.get(type) || []).map((listener) => listener(event));
    return { event, done: Promise.all(results.map((result) => Promise.resolve(result))) };
  }

  append(...elements) {
    for (const element of elements) {
      element.parentElement = this;
      this.children.push(element);
    }
  }

  replaceChildren(...elements) {
    this.children = [];
    this._textContent = "";
    this.append(...elements);
  }

  setAttribute(name, value) { this.attributes.set(name, String(value)); }
  getAttribute(name) { return this.attributes.get(name) ?? null; }
  removeAttribute(name) { this.attributes.delete(name); }
  focus() { this.document.activeElement = this; }
  remove() {
    if (!this.parentElement) return;
    this.parentElement.children = this.parentElement.children.filter((child) => child !== this);
    this.parentElement = null;
  }

  querySelector(selector) {
    if (selector === "[data-fact-statement]") return this.factStatement || null;
    if (selector === "[data-fact-source]") return this.factSource || null;
    return null;
  }

  querySelectorAll(selector) {
    if (this.id === "facts-list" && selector === "[data-fact-entry]") return this.children;
    return [];
  }
}

class FakeDocument {
  constructor() {
    this.elements = new Map();
    this.localized = [];
    this.localizedPlaceholders = [];
    this.documentElement = this.element("html", "document-element");
    this.activeElement = this.element("body", "body");
  }

  element(tagName, id) {
    const element = new FakeElement(tagName, id, this);
    if (id) this.elements.set(id, element);
    return element;
  }

  getElementById(id) { return this.elements.get(id) || null; }
  createElement(tagName) { return new FakeElement(tagName, "", this); }

  querySelectorAll(selector) {
    if (selector === "[data-i18n]") return this.localized;
    if (selector === "[data-i18n-placeholder]") return this.localizedPlaceholders;
    return [];
  }
}

const ids = [
  "negotiation-form", "facts-list", "interface-locale", "response-locale", "feedback",
  "submit-button", "brief-empty-state", "brief-content", "brief-panel", "brief-title",
  "objective", "constraints", "concession-limits", "add-fact", "positions-list",
  "priorities-list", "scenarios-list", "questions-list", "concessions-list",
  "evidence-list", "assumptions-list", "context-chat", "chat-form", "chat-turns",
  "chat-message", "chat-message-label", "chat-send-button", "chat-feedback", "chat-history-note",
  "response-language-notice", "chat-title"
];

const localizedCopy = {
  es: {
    responseLanguageNotice: "El idioma se elige al preparar cada borrador. Cambiarlo no modifica un borrador ya creado.",
    chatTitle: "Refiná este borrador",
    chatDescription: "Cada mensaje refina el mismo borrador. El servidor devuelve el borrador actualizado, no una respuesta de chat.",
    chatHistoryNote: "Al volver a abrir esta página se restaura el borrador, no el historial de mensajes. Aquí solo se muestran los mensajes enviados durante esta página.",
    chatLanguageNotice: "Los refinamientos usan el idioma elegido cuando se creó este borrador. Cambiar el idioma de interfaz o el selector del formulario no cambia ese idioma.",
    chatMessageLabel: "¿Qué querés revisar o precisar?",
    chatMessagePlaceholder: "Por ejemplo: aclarar los riesgos de este escenario",
    chatSend: "Actualizar borrador",
    chatReady: "El borrador de arriba se actualizó. El servidor no devolvió una respuesta de chat separada.",
    chatGenerationFailed: "No se pudo actualizar el borrador. Tu mensaje sigue en el campo; podés volver a intentar."
  },
  en: {
    responseLanguageNotice: "The language is chosen when each draft is prepared. Changing it does not change an existing draft.",
    chatTitle: "Refine this draft",
    chatDescription: "Each message refines the same draft. The server returns the updated brief, not a chat reply.",
    chatHistoryNote: "When this page is reopened, the brief is restored, not the message history. Only messages sent during this page are shown here.",
    chatLanguageNotice: "Refinements use the language chosen when this draft was created. Changing the interface language or form selector does not change that language.",
    chatMessageLabel: "What would you like to review or clarify?",
    chatMessagePlaceholder: "For example: clarify the risks in this scenario",
    chatSend: "Update draft",
    chatReady: "The brief above was updated. The server did not return a separate chat reply.",
    chatGenerationFailed: "The brief could not be updated. Your message remains in the field; you can try again."
  }
};

function makeEnvironment(fetchImpl) {
  const document = new FakeDocument();
  for (const id of ids) document.element("div", id);
  document.getElementById("negotiation-form").tagName = "FORM";
  document.getElementById("chat-form").tagName = "FORM";
  document.getElementById("chat-turns").tagName = "OL";
  document.getElementById("chat-message").tagName = "TEXTAREA";
  document.getElementById("chat-message").value = "";
  document.getElementById("context-chat").hidden = true;
  document.getElementById("chat-send-button").disabled = false;
  document.getElementById("interface-locale").value = "es";
  document.getElementById("response-locale").value = "es";
  document.getElementById("objective").value = "Prepare a renewal";
  document.getElementById("constraints").value = "";
  document.getElementById("concession-limits").value = "";

  const factRow = document.element("div", "fact-row");
  factRow.dataset.factEntry = "";
  factRow.factStatement = document.element("textarea", "fact-statement");
  factRow.factStatement.value = "The contract expires in June";
  factRow.factSource = document.element("input", "fact-source");
  factRow.factSource.value = "Signed contract";
  document.getElementById("facts-list").append(factRow);

  const translatedIds = {
    responseLanguageNotice: "response-language-notice",
    chatTitle: "chat-title",
    chatHistoryNote: "chat-history-note",
    chatMessageLabel: "chat-message-label",
    chatSend: "chat-send-button"
  };
  for (const key of Object.keys(localizedCopy.es)) {
    const element = translatedIds[key]
      ? document.getElementById(translatedIds[key])
      : document.element("span", `translation-${key}`);
    element.dataset.i18n = key;
    document.localized.push(element);
  }
  const message = document.getElementById("chat-message");
  message.dataset.i18nPlaceholder = "chatMessagePlaceholder";
  document.localizedPlaceholders.push(message);

  const capturedLogs = [];
  vm.runInNewContext(appSource, {
    document,
    fetch: fetchImpl,
    Element: FakeElement,
    console: {
      log: (...values) => capturedLogs.push(values),
      warn: (...values) => capturedLogs.push(values),
      error: (...values) => capturedLogs.push(values)
    }
  }, { filename: "app.js" });

  return { document, capturedLogs };
}

function response(data, { status = 200, ok = status >= 200 && status < 300 } = {}) {
  return { ok, status, async json() { return data; } };
}

function deferred() {
  let resolve;
  const promise = new Promise((done) => { resolve = done; });
  return { promise, resolve };
}

async function start(fetchImpl) {
  const environment = makeEnvironment(fetchImpl);
  await new Promise((resolve) => setImmediate(resolve));
  return environment;
}

function translate(env, locale) {
  const control = env.document.getElementById("interface-locale");
  control.value = locale;
  return control.emit("change").done;
}

function submittedMessages(env) {
  return env.document.getElementById("chat-turns").children.map((turn) => turn.textContent);
}

function assertChatVisible(env) {
  assert.equal(env.document.getElementById("context-chat").hidden, false, "chat is available with a brief");
}

test("chat markup exposes labelled keyboard controls and explains brief, history, and language limits in both locales", async () => {
  for (const marker of [
    'id="context-chat"', 'id="chat-form"', 'id="chat-message"', 'for="chat-message"',
    'id="chat-send-button"', 'type="submit"', 'id="chat-turns"', 'aria-live="polite"',
    'data-i18n="responseLanguageNotice"', 'data-i18n="chatTitle"', 'data-i18n="chatDescription"',
    'data-i18n="chatHistoryNote"', 'data-i18n="chatLanguageNotice"', 'data-i18n="chatMessageLabel"',
    'data-i18n="chatSend"', 'role="log"', 'aria-labelledby="chat-title"' 
  ]) assert.ok(htmlSource.includes(marker), `index.html is missing ${marker}`);

  const env = await start(async () => response(emptyBrief));
  assert.equal(env.document.getElementById("response-language-notice").textContent, localizedCopy.es.responseLanguageNotice);
  assert.equal(env.document.getElementById("chat-title").textContent, localizedCopy.es.chatTitle);
  assert.equal(env.document.getElementById("translation-chatDescription").textContent, localizedCopy.es.chatDescription);
  assert.equal(env.document.getElementById("chat-message-label").textContent, localizedCopy.es.chatMessageLabel);
  assert.equal(env.document.getElementById("chat-send-button").textContent, localizedCopy.es.chatSend);
  assert.equal(env.document.getElementById("chat-history-note").textContent, localizedCopy.es.chatHistoryNote);
  assert.equal(env.document.getElementById("translation-chatLanguageNotice").textContent, localizedCopy.es.chatLanguageNotice);
  await translate(env, "en");
  assert.equal(env.document.getElementById("response-language-notice").textContent, localizedCopy.en.responseLanguageNotice);
  assert.equal(env.document.getElementById("chat-title").textContent, localizedCopy.en.chatTitle);
  assert.equal(env.document.getElementById("translation-chatDescription").textContent, localizedCopy.en.chatDescription);
  assert.equal(env.document.getElementById("chat-message-label").textContent, localizedCopy.en.chatMessageLabel);
  assert.equal(env.document.getElementById("chat-send-button").textContent, localizedCopy.en.chatSend);
  assert.equal(env.document.getElementById("chat-history-note").textContent, localizedCopy.en.chatHistoryNote);
  assert.equal(env.document.getElementById("translation-chatLanguageNotice").textContent, localizedCopy.en.chatLanguageNotice);
  assert.equal(env.document.getElementById("chat-message").getAttribute("placeholder"), localizedCopy.en.chatMessagePlaceholder);
});

test("chat submits are serialized, use same-origin credentials, update the brief without moving focus, and clear successful text", async () => {
  const first = deferred();
  const second = deferred();
  const calls = [];
  let concurrent = 0;
  let maxConcurrent = 0;
  const env = await start(async (url, options) => {
    calls.push({ url, options });
    if (options.method !== "POST") return response(emptyBrief);
    concurrent += 1;
    maxConcurrent = Math.max(maxConcurrent, concurrent);
    const pending = calls.filter((call) => call.options.method === "POST").length === 1
      ? first.promise
      : second.promise;
    const result = await pending;
    concurrent -= 1;
    return result;
  });
  assertChatVisible(env);

  const textarea = env.document.getElementById("chat-message");
  const chatForm = env.document.getElementById("chat-form");
  textarea.value = "Clarify the timing risk";
  textarea.focus();
  const firstSubmit = chatForm.emit("submit");
  assert.equal(firstSubmit.event.defaultPrevented, true);
  assert.equal(calls.length, 2, "one initial restore and one chat request are expected");
  assert.equal(calls[1].url, "/api/negotiations/messages");
  assert.equal(calls[1].options.method, "POST");
  assert.equal(calls[1].options.credentials, "same-origin");
  assert.deepEqual(JSON.parse(calls[1].options.body), { message: "Clarify the timing risk" });
  chatForm.emit("submit");
  assert.equal(calls.length, 2, "a second submit must not overlap the in-flight request");
  assert.equal(env.document.getElementById("chat-send-button").getAttribute("aria-disabled"), "true");
  assert.equal(env.document.getElementById("chat-form").getAttribute("aria-busy"), "true");

  first.resolve(response(emptyBrief));
  await firstSubmit.done;
  assert.equal(maxConcurrent, 1);
  assert.deepEqual(submittedMessages(env), ["Clarify the timing risk"]);
  assert.equal(textarea.value, "", "successful send clears the submitted text");
  assert.equal(env.document.activeElement, textarea, "chat update must not steal focus to the brief");
  assert.equal(env.document.getElementById("chat-feedback").textContent, localizedCopy.es.chatReady);

  textarea.value = "<img src=x onerror=alert(1)>";
  const secondSubmit = chatForm.emit("submit");
  assert.equal(calls.length, 3);
  assert.deepEqual(JSON.parse(calls[2].options.body), { message: "<img src=x onerror=alert(1)>" });
  second.resolve(response(emptyBrief));
  await secondSubmit.done;
  assert.equal(maxConcurrent, 1);
  assert.deepEqual(submittedMessages(env), ["Clarify the timing risk", "<img src=x onerror=alert(1)>"]);
  assert.equal(textarea.value, "");
  assert.deepEqual(env.capturedLogs, [], "negotiation content must not be written to console logs");
});

test("a failed chat request keeps typed text and reports the error in the selected locale", async () => {
  const calls = [];
  const env = await start(async (url, options) => {
    calls.push({ url, options });
    if (options.method !== "POST") return response(emptyBrief);
    return response({ error: "generation_failed" }, { status: 502 });
  });
  assertChatVisible(env);
  await translate(env, "en");
  const textarea = env.document.getElementById("chat-message");
  textarea.value = "Keep this text after the provider error";
  const submit = env.document.getElementById("chat-form").emit("submit");
  await submit.done;
  assert.equal(textarea.value, "Keep this text after the provider error");
  assert.deepEqual(submittedMessages(env), []);
  assert.equal(env.document.getElementById("chat-feedback").textContent, localizedCopy.en.chatGenerationFailed);
  assert.equal(calls[1].options.credentials, "same-origin");
});

test("a newly created negotiation clears prior page-local turns and prevents session leakage", async () => {
  const calls = [];
  const replies = [
    response(null, { status: 404 }),
    response(emptyBrief), response(emptyBrief), response(emptyBrief), response(emptyBrief)
  ];
  const env = await start(async (url, options) => {
    calls.push({ url, options });
    return replies.shift();
  });
  const createForm = env.document.getElementById("negotiation-form");
  await createForm.emit("submit").done;
  assertChatVisible(env);
  assert.equal(env.document.activeElement, env.document.getElementById("brief-title"), "form-created briefs retain their focus behavior");

  const textarea = env.document.getElementById("chat-message");
  textarea.value = "Old negotiation detail";
  await env.document.getElementById("chat-form").emit("submit").done;
  assert.deepEqual(submittedMessages(env), ["Old negotiation detail"]);

  env.document.getElementById("objective").value = "Prepare a different renewal";
  await createForm.emit("submit").done;
  assert.deepEqual(submittedMessages(env), [], "a successful new negotiation clears the previous transcript");
  assert.equal(textarea.value, "", "a new negotiation clears an unsent message from the previous session");
  textarea.value = "New negotiation detail";
  await env.document.getElementById("chat-form").emit("submit").done;
  assert.deepEqual(submittedMessages(env), ["New negotiation detail"]);
  assert.equal(submittedMessages(env).some((turn) => turn.includes("Old negotiation")), false);
  assert.deepEqual(JSON.parse(calls[2].options.body), { message: "Old negotiation detail" });
  assert.deepEqual(JSON.parse(calls[3].options.body).objective, "Prepare a different renewal");
  assert.deepEqual(JSON.parse(calls[4].options.body), { message: "New negotiation detail" });
});

test("restoring a brief does not claim that the unavailable chat history was restored", async () => {
  const calls = [];
  const env = await start(async (url, options) => {
    calls.push({ url, options });
    return response(emptyBrief);
  });
  assertChatVisible(env);
  assert.deepEqual(submittedMessages(env), []);
  assert.equal(env.document.getElementById("chat-history-note").textContent, localizedCopy.es.chatHistoryNote);
  assert.deepEqual(calls.map((call) => call.url), ["/api/negotiations"]);
  assert.equal(calls[0].options.credentials, "same-origin");
});
