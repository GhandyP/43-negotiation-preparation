(() => {
  const copy = {
    es: {
      interfaceLanguage: "Idioma de interfaz",
      pageTitle: "Prepará tu negociación con claridad.",
      pageIntro: "Ordená lo que sabés, lo que necesitás y tus límites. El borrador te ayuda a pensar; las decisiones siguen siendo tuyas.",
      formTitle: "Tu punto de partida",
      formIntro: "Compartí el objetivo, los hechos que lo respaldan y las condiciones que no querés perder de vista.",
      objectiveLabel: "Objetivo de la negociación",
      objectivePlaceholder: "¿Qué querés lograr?",
      factsLegend: "Hechos y fuentes",
      factsHelp: "Anotá cada hecho junto con la fuente que lo respalda. No agregues datos que todavía no verificaste.",
      factStatementLabel: "Hecho",
      factStatementPlaceholder: "¿Qué sabés?",
      factSourceLabel: "Fuente",
      factSourcePlaceholder: "¿De dónde surge?",
      removeFact: "Quitar hecho",
      addFact: "Agregar otro hecho",
      constraintsLabel: "Restricciones y condiciones",
      constraintsPlaceholder: "Una condición por línea",
      constraintsHint: "Incluí plazos, dependencias o condiciones que afectan el acuerdo.",
      authorityLabel: "Límites para posibles concesiones",
      authorityPlaceholder: "Un límite por línea",
      authorityHint: "Sin límites explícitos, el borrador no sugerirá concesiones.",
      optional: "opcional",
      responseLanguage: "Idioma del borrador",
      responseLanguageNotice: "El idioma se elige al preparar cada borrador. Cambiarlo no modifica un borrador ya creado.",
      chatTitle: "Refiná este borrador",
      chatDescription: "Cada mensaje refina el mismo borrador. El servidor devuelve el borrador actualizado, no una respuesta de chat.",
      chatLanguageNotice: "Los refinamientos usan el idioma elegido cuando se creó este borrador. Cambiar el idioma de interfaz o el selector del formulario no cambia ese idioma.",
      chatHistoryNote: "Al volver a abrir esta página se restaura el borrador, no el historial de mensajes. Aquí solo se muestran los mensajes enviados durante esta página.",
      chatMessageLabel: "¿Qué querés revisar o precisar?",
      chatMessagePlaceholder: "Por ejemplo: aclarar los riesgos de este escenario",
      chatSend: "Actualizar borrador",
      prepareBrief: "Preparar borrador",
      briefTitle: "Tu resumen de negociación",
      briefDescription: "Un borrador estructurado para revisar, corregir y llevar a la conversación.",
      emptyTitle: "El espacio está listo.",
      emptyDescription: "Cuando prepares un borrador, vas a encontrar posiciones, prioridades, escenarios, preguntas, concesiones, evidencia vinculada a tus hechos y supuestos por verificar.",
      positionsTitle: "Posiciones",
      positionsHint: "Qué querés proponer y por qué.",
      prioritiesTitle: "Prioridades",
      prioritiesHint: "Qué importa más y qué lo respalda.",
      scenariosTitle: "Escenarios",
      scenariosHint: "Posibles caminos y sus supuestos.",
      questionsTitle: "Preguntas por aclarar",
      questionsHint: "Lo que conviene confirmar.",
      concessionsTitle: "Concesiones posibles",
      concessionsHint: "Solo dentro de los límites que indiques.",
      evidenceTitle: "Evidencia vinculada",
      evidenceHint: "Afirmaciones conectadas con tus hechos y fuentes.",
      assumptionsTitle: "Supuestos para verificar",
      assumptionsHint: "Puntos que todavía necesitan confirmación.",
      footerPrivacy: "El borrador vive en la memoria de este servidor; no se guarda como historial persistente.",
      loading: "Preparando el borrador…",
      chatLoading: "Actualizando el borrador…",
      chatReady: "El borrador de arriba se actualizó. El servidor no devolvió una respuesta de chat separada.",
      chatRequired: "Escribí un mensaje antes de enviarlo.",
      chatServiceUnavailable: "El servicio no está disponible para actualizar este borrador. Tu mensaje sigue en el campo.",
      chatNetworkError: "No pudimos llegar al servidor local. Tu mensaje sigue en el campo; volvé a intentar.",
      chatGenericError: "No se pudo actualizar el borrador. Tu mensaje sigue en el campo; podés volver a intentar.",
      chatInvalidInput: "No se pudo procesar este mensaje. Revisalo e intentá de nuevo.",
      chatInvalidOrigin: "La solicitud no coincide con el origen de esta página. Abrí la aplicación desde su dirección local.",
      chatRequestTooLarge: "El mensaje supera el límite permitido. Acortalo e intentá de nuevo.",
      chatGenerationFailed: "No se pudo actualizar el borrador. Tu mensaje sigue en el campo; podés volver a intentar.",
      ready: "El borrador está listo para revisar.",
      serviceUnavailable: "El servicio de preparación no está disponible. Revisá la configuración local e intentá más tarde.",
      networkError: "No pudimos llegar al servidor local. Verificá que la aplicación siga abierta y volvé a intentar.",
      genericError: "No se pudo preparar el borrador. Revisá los datos e intentá de nuevo.",
      invalidInput: "Revisá estos datos:",
      invalidOrigin: "La solicitud no coincide con el origen de esta página. Abrí la aplicación desde su dirección local.",
      requestTooLarge: "El contenido supera el límite permitido. Acortá los campos e intentá de nuevo.",
      generationFailed: "No se pudo preparar el borrador. Tus datos siguen en el formulario; podés volver a intentar.",
      emptySection: "Todavía no hay contenido en esta sección.",
      rationaleLabel: "Motivo:",
      purposeLabel: "Para qué:",
      assumptionLabel: "Supuesto:",
      factLabel: "Hecho relacionado:",
      sourceLabel: "Fuente:",
      authorityLimitLabel: "Límite indicado:",
      fields: { objective: "Objetivo", facts: "Hechos", constraints: "Condiciones", authority: "Límites", language: "Idioma", general: "Dato" },
      issues: {
        required: "completá este campo.",
        missing_context: "agregá hechos con sus fuentes para fundamentar el borrador.",
        authority_missing: "sin límites de concesión definidos, no se sugerirán concesiones.",
        unsupported_locale: "elegí Español o English.",
        unsupported_evidence: "la afirmación no coincide con un hecho y una fuente informados.",
        authority_required: "no se pueden proponer concesiones sin autorización explícita.",
        unsupported_limit: "el límite no coincide con los que informaste.",
        generic: "revisá este dato."
      }
    },
    en: {
      interfaceLanguage: "Interface language",
      pageTitle: "Prepare your negotiation with clarity.",
      pageIntro: "Organize what you know, what you need, and your limits. The draft helps you think; the decisions remain yours.",
      formTitle: "Your starting point",
      formIntro: "Share the objective, the facts that support it, and the conditions you want to keep in view.",
      objectiveLabel: "Negotiation objective",
      objectivePlaceholder: "What do you want to achieve?",
      factsLegend: "Facts and sources",
      factsHelp: "Pair each fact with its supporting source. Leave out details you have not verified.",
      factStatementLabel: "Fact",
      factStatementPlaceholder: "What do you know?",
      factSourceLabel: "Source",
      factSourcePlaceholder: "Where does it come from?",
      removeFact: "Remove fact",
      addFact: "Add another fact",
      constraintsLabel: "Constraints and conditions",
      constraintsPlaceholder: "One condition per line",
      constraintsHint: "Include deadlines, dependencies, or conditions that affect an agreement.",
      authorityLabel: "Limits for possible concessions",
      authorityPlaceholder: "One limit per line",
      authorityHint: "Without explicit limits, the draft will not suggest concessions.",
      optional: "optional",
      responseLanguage: "Draft language",
      responseLanguageNotice: "The language is chosen when each draft is prepared. Changing it does not change an existing draft.",
      chatTitle: "Refine this draft",
      chatDescription: "Each message refines the same draft. The server returns the updated brief, not a chat reply.",
      chatLanguageNotice: "Refinements use the language chosen when this draft was created. Changing the interface language or form selector does not change that language.",
      chatHistoryNote: "When this page is reopened, the brief is restored, not the message history. Only messages sent during this page are shown here.",
      chatMessageLabel: "What would you like to review or clarify?",
      chatMessagePlaceholder: "For example: clarify the risks in this scenario",
      chatSend: "Update draft",
      prepareBrief: "Prepare draft",
      briefTitle: "Your negotiation brief",
      briefDescription: "A structured draft to review, revise, and take into the conversation.",
      emptyTitle: "This space is ready.",
      emptyDescription: "Your draft will bring together positions, priorities, scenarios, questions, concessions, evidence linked to your facts, and assumptions to verify.",
      positionsTitle: "Positions",
      positionsHint: "What you may propose and why.",
      prioritiesTitle: "Priorities",
      prioritiesHint: "What matters most and what supports it.",
      scenariosTitle: "Scenarios",
      scenariosHint: "Possible paths and their assumptions.",
      questionsTitle: "Questions to clarify",
      questionsHint: "What may need confirmation.",
      concessionsTitle: "Possible concessions",
      concessionsHint: "Only within the limits you provide.",
      evidenceTitle: "Linked evidence",
      evidenceHint: "Claims connected to your facts and sources.",
      assumptionsTitle: "Assumptions to verify",
      assumptionsHint: "Points that still need confirmation.",
      footerPrivacy: "The draft lives in this server's memory; it is not saved as a persistent history.",
      loading: "Preparing the draft…",
      chatLoading: "Updating the draft…",
      chatReady: "The brief above was updated. The server did not return a separate chat reply.",
      chatRequired: "Write a message before sending it.",
      chatServiceUnavailable: "The service is unavailable to update this brief. Your message remains in the field.",
      chatNetworkError: "We could not reach the local server. Your message remains in the field; try again.",
      chatGenericError: "The brief could not be updated. Your message remains in the field; you can try again.",
      chatInvalidInput: "This message could not be processed. Review it and try again.",
      chatInvalidOrigin: "This request does not match the page origin. Open the application from its local address.",
      chatRequestTooLarge: "The message exceeds the allowed limit. Shorten it and try again.",
      chatGenerationFailed: "The brief could not be updated. Your message remains in the field; you can try again.",
      ready: "The draft is ready for review.",
      serviceUnavailable: "The preparation service is unavailable. Check the local configuration and try again later.",
      networkError: "We could not reach the local server. Make sure the application is still running and try again.",
      genericError: "The draft could not be prepared. Review the information and try again.",
      invalidInput: "Review these details:",
      invalidOrigin: "This request does not match the page origin. Open the application from its local address.",
      requestTooLarge: "The content exceeds the allowed limit. Shorten the fields and try again.",
      generationFailed: "The draft could not be prepared. Your entries remain in the form; you can try again.",
      emptySection: "There is no content in this section yet.",
      rationaleLabel: "Reason:",
      purposeLabel: "Purpose:",
      assumptionLabel: "Assumption:",
      factLabel: "Related fact:",
      sourceLabel: "Source:",
      authorityLimitLabel: "Stated limit:",
      fields: { objective: "Objective", facts: "Facts", constraints: "Conditions", authority: "Limits", language: "Language", general: "Field" },
      issues: {
        required: "complete this field.",
        missing_context: "add facts with their sources to ground the draft.",
        authority_missing: "without defined concession limits, no concessions will be suggested.",
        unsupported_locale: "choose Español or English.",
        unsupported_evidence: "the claim does not match a supplied fact and source.",
        authority_required: "concessions cannot be proposed without explicit authority.",
        unsupported_limit: "the limit does not match the ones you provided.",
        generic: "review this field."
      }
    }
  };

  const form = document.getElementById("negotiation-form");
  const factsList = document.getElementById("facts-list");
  const localeSelect = document.getElementById("interface-locale");
  const responseLocale = document.getElementById("response-locale");
  const feedback = document.getElementById("feedback");
  const submitButton = document.getElementById("submit-button");
  const emptyState = document.getElementById("brief-empty-state");
  const briefContent = document.getElementById("brief-content");
  const briefPanel = document.getElementById("brief-panel");
  const contextChat = document.getElementById("context-chat");
  const chatForm = document.getElementById("chat-form");
  const chatTurns = document.getElementById("chat-turns");
  const chatMessage = document.getElementById("chat-message");
  const chatSendButton = document.getElementById("chat-send-button");
  const chatFeedback = document.getElementById("chat-feedback");
  let factSequence = 1;
  let chatSending = false;
  let creatingNegotiation = false;

  function language() { return copy[localeSelect.value] || copy.es; }

  function translatePage() {
    const locale = localeSelect.value;
    document.documentElement.lang = locale;
    document.querySelectorAll("[data-i18n]").forEach((element) => {
      const value = language()[element.dataset.i18n];
      if (typeof value === "string") element.textContent = value;
    });
    document.querySelectorAll("[data-i18n-placeholder]").forEach((element) => {
      const value = language()[element.dataset.i18nPlaceholder];
      if (typeof value === "string") element.setAttribute("placeholder", value);
    });
  }

  function clearFeedback() {
    feedback.replaceChildren();
    feedback.hidden = true;
  }

  function clearChatFeedback() {
    chatFeedback.replaceChildren();
    chatFeedback.hidden = true;
  }

  function showChatFeedback(key) {
    chatFeedback.replaceChildren();
    const summary = document.createElement("p");
    summary.textContent = language()[key] || language().chatGenericError;
    chatFeedback.append(summary);
    chatFeedback.hidden = false;
  }

  function showChatAPIError(data) {
    const keyByCode = {
      invalid_input: "chatInvalidInput",
      invalid_origin: "chatInvalidOrigin",
      request_too_large: "chatRequestTooLarge",
      service_unavailable: "chatServiceUnavailable",
      generation_failed: "chatGenerationFailed"
    };
    showChatFeedback(keyByCode[data && data.error] || "chatGenericError");
  }

  function resetChat() {
    chatTurns.replaceChildren();
    chatMessage.value = "";
    clearChatFeedback();
  }

  function showFeedback(key, issues) {
    const text = language();
    feedback.replaceChildren();
    const summary = document.createElement("p");
    summary.textContent = text[key] || text.genericError;
    feedback.append(summary);
    if (Array.isArray(issues) && issues.length > 0) {
      const list = document.createElement("ul");
      issues.forEach((issue) => {
        const field = String(issue && issue.field || "").split(".")[0].split("[")[0];
        const fieldName = text.fields[field] || text.fields.general;
        const detail = text.issues[issue && issue.code] || text.issues.generic;
        const item = document.createElement("li");
        item.textContent = fieldName + ": " + detail;
        list.append(item);
      });
      feedback.append(list);
    }
    feedback.hidden = false;
  }

  function addFactRow() {
    const original = factsList.querySelector("[data-fact-entry]");
    const row = original.cloneNode(true);
    factSequence += 1;
    const statement = row.querySelector("[data-fact-statement]");
    const source = row.querySelector("[data-fact-source]");
    const statementLabel = statement.closest(".field").querySelector("label");
    const sourceLabel = source.closest(".field").querySelector("label");
    statement.id = "fact-statement-" + factSequence;
    source.id = "fact-source-" + factSequence;
    statementLabel.htmlFor = statement.id;
    sourceLabel.htmlFor = source.id;
    statement.value = "";
    source.value = "";
    row.querySelector("[data-remove-fact]").hidden = false;
    factsList.append(row);
    translatePage();
    statement.focus();
  }

  function showAPIError(data) {
    const keyByCode = {
      invalid_input: "invalidInput",
      invalid_origin: "invalidOrigin",
      request_too_large: "requestTooLarge",
      service_unavailable: "serviceUnavailable",
      generation_failed: "generationFailed"
    };
    const key = keyByCode[data && data.error] || "genericError";
    showFeedback(key, data && data.error === "invalid_input" ? data.issues : []);
  }

  function makeEntry(title, details) {
    const item = document.createElement("li");
    item.className = "brief-item";
    if (title) {
      const heading = document.createElement("h4");
      heading.textContent = title;
      item.append(heading);
    }
    details.filter(Boolean).forEach((detail) => {
      const paragraph = document.createElement("p");
      paragraph.textContent = detail;
      item.append(paragraph);
    });
    return item;
  }

  function fillList(id, items, titleFor, detailsFor) {
    const list = document.getElementById(id);
    list.replaceChildren();
    if (!Array.isArray(items) || items.length === 0) {
      const empty = document.createElement("li");
      empty.className = "brief-empty-line";
      empty.textContent = language().emptySection;
      list.append(empty);
      return;
    }
    items.forEach((entry) => list.append(makeEntry(titleFor(entry), detailsFor(entry))));
  }

  function fillStrings(id, items) {
    fillList(id, items, () => "", (value) => [String(value)]);
  }

  function renderBrief(brief, { focus = true } = {}) {
    const text = language();
    fillList("positions-list", brief.positions, (item) => item.statement, (item) => [
      item.rationale ? text.rationaleLabel + " " + item.rationale : ""
    ]);
    fillList("priorities-list", brief.priorities, (item) => item.name, (item) => [
      item.rationale ? text.rationaleLabel + " " + item.rationale : ""
    ]);
    fillList("scenarios-list", brief.scenarios, (item) => item.name, (item) => [
      item.description,
      ...(Array.isArray(item.assumptions) ? item.assumptions.map((value) => text.assumptionLabel + " " + value) : [])
    ]);
    fillList("questions-list", brief.questions, (item) => item.question, (item) => [
      item.purpose ? text.purposeLabel + " " + item.purpose : ""
    ]);
    fillList("concessions-list", brief.concessionMatrix, (item) => item.proposal, (item) => [
      item.authorityLimit ? text.authorityLimitLabel + " " + item.authorityLimit : ""
    ]);
    fillList("evidence-list", brief.evidence, (item) => item.claim, (item) => [
      item.factStatement ? text.factLabel + " " + item.factStatement : "",
      item.source ? text.sourceLabel + " " + item.source : ""
    ]);
    fillStrings("assumptions-list", brief.assumptions);
    emptyState.hidden = true;
    briefContent.hidden = false;
    contextChat.hidden = false;
    chatSendButton.removeAttribute("aria-disabled");
    briefPanel.classList.add("is-ready");
    if (focus) document.getElementById("brief-title").focus();
  }

  function collectLines(value) {
    return value.split("\n").map((line) => line.trim()).filter(Boolean);
  }

  function collectInput() {
    const facts = Array.from(factsList.querySelectorAll("[data-fact-entry]"))
      .map((row) => ({
        statement: row.querySelector("[data-fact-statement]").value.trim(),
        source: row.querySelector("[data-fact-source]").value.trim()
      }))
      .filter((fact) => fact.statement || fact.source);
    const limits = collectLines(document.getElementById("concession-limits").value);
    const input = {
      objective: document.getElementById("objective").value,
      facts,
      constraints: collectLines(document.getElementById("constraints").value).map((description) => ({ description })),
      language: { interface: localeSelect.value, response: responseLocale.value }
    };
    if (limits.length > 0) input.authority = { concessionLimits: limits };
    return input;
  }

  async function parseResponse(response) {
    try { return await response.json(); } catch (_) { return null; }
  }

  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (chatSending || creatingNegotiation) return;
    creatingNegotiation = true;
    chatSendButton.setAttribute("aria-disabled", "true");
    clearFeedback();
    submitButton.disabled = true;
    form.setAttribute("aria-busy", "true");
    showFeedback("loading", []);
    try {
      const response = await fetch("/api/negotiations", {
        method: "POST",
        credentials: "same-origin",
        headers: { "Content-Type": "application/json", "Accept": "application/json" },
        body: JSON.stringify(collectInput())
      });
      const data = await parseResponse(response);
      if (!response.ok) {
        showAPIError(data);
        return;
      }
      if (!data || typeof data !== "object") {
        showFeedback("genericError", []);
        return;
      }
      resetChat();
      renderBrief(data);
      showFeedback("ready", []);
    } catch (_) {
      showFeedback("networkError", []);
    } finally {
      creatingNegotiation = false;
      submitButton.disabled = false;
      if (contextChat.hidden) chatSendButton.setAttribute("aria-disabled", "true");
      else chatSendButton.removeAttribute("aria-disabled");
      form.removeAttribute("aria-busy");
    }
  });

  chatForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (chatSending || creatingNegotiation || contextChat.hidden) return;
    const message = chatMessage.value;
    if (!message.trim()) {
      showChatFeedback("chatRequired");
      return;
    }
    chatSending = true;
    chatSendButton.setAttribute("aria-disabled", "true");
    submitButton.setAttribute("aria-disabled", "true");
    chatForm.setAttribute("aria-busy", "true");
    clearChatFeedback();
    showChatFeedback("chatLoading");
    try {
      const response = await fetch("/api/negotiations/messages", {
        method: "POST",
        credentials: "same-origin",
        headers: { "Content-Type": "application/json", "Accept": "application/json" },
        body: JSON.stringify({ message })
      });
      const data = await parseResponse(response);
      if (!response.ok) {
        showChatAPIError(data);
        return;
      }
      if (!data || typeof data !== "object") {
        showChatFeedback("chatGenericError");
        return;
      }
      renderBrief(data, { focus: false });
      const turn = document.createElement("li");
      turn.className = "chat-turn";
      turn.textContent = message;
      chatTurns.append(turn);
      if (chatMessage.value === message) chatMessage.value = "";
      showChatFeedback("chatReady");
    } catch (_) {
      showChatFeedback("chatNetworkError");
    } finally {
      chatSending = false;
      chatSendButton.removeAttribute("aria-disabled");
      submitButton.removeAttribute("aria-disabled");
      chatForm.removeAttribute("aria-busy");
    }
  });

  document.getElementById("add-fact").addEventListener("click", addFactRow);
  factsList.addEventListener("click", (event) => {
    const button = event.target instanceof Element ? event.target.closest("[data-remove-fact]") : null;
    if (!button || factsList.querySelectorAll("[data-fact-entry]").length < 2) return;
    const row = button.closest("[data-fact-entry]");
    const focusTarget = row.nextElementSibling?.querySelector("[data-fact-statement]")
      || row.previousElementSibling?.querySelector("[data-fact-statement]")
      || document.getElementById("add-fact");
    row.remove();
    focusTarget.focus();
  });
  localeSelect.addEventListener("change", () => {
    translatePage();
    clearFeedback();
    clearChatFeedback();
  });

  async function restoreBrief() {
    try {
      const response = await fetch("/api/negotiations", { credentials: "same-origin", headers: { "Accept": "application/json" } });
      if (response.status === 404) return;
      if (!response.ok) {
        showFeedback("genericError", []);
        return;
      }
      const data = await parseResponse(response);
      if (data && typeof data === "object") renderBrief(data, { focus: false });
    } catch (_) {
      showFeedback("networkError", []);
    }
  }

  translatePage();
  restoreBrief();
})();
