(() => {
  const actions = `
    #side, #sideToggle, #nav, #navBack, .top .actions, #usageTab,
    #usageToSet, #usageCheckinAll, #usageClear, #quotaOff,
    #view-usage :is(.us-more, .us-handle, .us-unhide, .us-showall, .quota-fix,
      .quota-refresh, .acct-warm, .quota-acts, .quota-autoreset button,
      .quota-credits button, .quota-resets button, .wb-checkin button)
  `;
  const requestLink = "#view-usage #usageScope button.link";
  const links = "#view-usage :is(a[href], area[href]):not([href^='#'])";
  const restricted = `${actions}, ${requestLink}, ${links}`;
  const blocked = `${restricted}, [data-lens-link]`;
  const menuRows = "#view-usage :is(.subscription-card, #usageAgents .row, #usageModels .row)";

  function readPreference(key) {
    try { return localStorage.getItem(key); } catch { return null; }
  }

  function savePreference(key, value) {
    try { localStorage.setItem(key, value); } catch {}
  }

  function validCustomPeriod(value) {
    const range = periodDays(value);
    if (!range) return false;
    const from = `${range.from}T${range.fromAt || "00:00"}`;
    const to = `${range.to}T${range.toAt || "00:00"}`;
    const start = new Date(from + "Z");
    const end = new Date(to + "Z");
    if (!Number.isFinite(+start) || !Number.isFinite(+end) ||
        start.toISOString().slice(0, 16) !== from || end.toISOString().slice(0, 16) !== to) return false;
    // Match the proxy's range bounds. A date-only end includes the whole day.
    if (!range.toAt) end.setUTCDate(end.getUTCDate() + 1);
    const limit = new Date(start);
    limit.setUTCFullYear(limit.getUTCFullYear() + 11);
    return start < end && end < limit;
  }

  function installPreferences(event) {
    const script = event.target;
    if (!(script instanceof HTMLScriptElement) ||
        new URL(script.src).pathname !== "/plugins/usage/page.js") return;
    document.removeEventListener("load", installPreferences, true);

    // The native Usage functions are defined now, before start.js reads state
    // and requests the first summary. Keep the native controls and rendering.
    if (typeof setQuotaLeft === "function" && typeof applyPrefs === "function") {
      const key = "magpie-lens.quotaLeft";
      quotaLeft = readPreference(key) === "1";
      window.setQuotaLeft = (on) => {
        quotaLeft = on;
        savePreference(key, on ? "1" : "0");
        renderQuotas();
      };
      const applyNativePrefs = applyPrefs;
      window.applyPrefs = Object.assign((settings, rate) => {
        return applyNativePrefs({ ...settings, quotaLeft }, rate);
      }, applyNativePrefs);
    }

    if (typeof pickPeriod === "function" && typeof periodDays === "function" && typeof keptPeriod === "function") {
      const key = "magpie.usagePeriod";
      const explicit = params.get("period");
      const initial = explicit || readPreference(key);
      if (validCustomPeriod(initial) || (explicit && keptPeriod(explicit))) {
        period = typeof periodOf === "function" ? periodOf(initial) : initial;
        if (explicit) savePreference(key, explicit);
      }
      const pickNativePeriod = pickPeriod;
      window.pickPeriod = (id) => {
        if (validCustomPeriod(id)) savePreference(key, id);
        return pickNativePeriod(id);
      };
    }
  }
  document.addEventListener("load", installPreferences, true);

  function disable(element) {
    if (element.matches(links)) {
      // Keep the label available as text, including when a card renders later.
      element.removeAttribute("href");
      element.removeAttribute("tabindex");
      element.setAttribute("data-lens-link", "");
    } else if (element.matches("[data-lens-link][href]")) {
      element.removeAttribute("data-lens-link");
    }
    if (element.matches(actions)) {
      element.setAttribute("inert", "");
      element.setAttribute("data-lens-disabled", "");
    }
    if (element.matches(requestLink)) element.disabled = true;
  }

  function disableIn(root) {
    disable(root);
    root.querySelectorAll(restricted).forEach(disable);
  }

  // The native page replaces controls as quota and usage reads finish.
  new MutationObserver((changes) => {
    for (const change of changes) {
      if (change.type === "attributes") disable(change.target);
      for (const node of change.addedNodes) {
        if (node instanceof Element && node.isConnected) disableIn(node);
      }
    }
  }).observe(document.documentElement, { subtree: true, childList: true, attributes: true, attributeFilter: ["href"] });
  disableIn(document.documentElement);

  function blockAction(event) {
    if (!event.target.closest?.(blocked)) return;
    event.preventDefault();
    event.stopImmediatePropagation();
  }

  for (const type of ["click", "auxclick", "keydown"]) {
    window.addEventListener(type, blockAction, true);
  }

  window.addEventListener("contextmenu", (event) => {
    if (event.target.closest?.(menuRows)) event.stopImmediatePropagation();
  }, true);
  window.addEventListener("pointerdown", (event) => {
    blockAction(event);
    // The quota cards open their action menu on a touch hold. Preserve the
    // browser's scrolling and click behavior by leaving the default intact.
    if (event.pointerType === "touch" && event.target.closest?.("#subscriptionUsage .subscription-card")) {
      event.stopImmediatePropagation();
    }
  }, true);
  window.addEventListener("keydown", (event) => {
    // Cmd/Ctrl+K opens Magpie's settings search in the web UI.
    if ((event.metaKey || event.ctrlKey) && !event.altKey && !event.shiftKey && event.code === "KeyK") {
      event.stopImmediatePropagation();
    }
  }, true);
})();
