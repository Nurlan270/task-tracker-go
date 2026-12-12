(function ($, window) {
  "use strict";

  const config = window.TASK_TRACKER_CONFIG;
  const endpoints = config.ENDPOINTS;
  let refreshPromise = null;
  let sessionVersion = 0;

  function parseBody(text) {
    if (!text) return {};
    if (typeof text === "object") return text;
    try { return JSON.parse(text); } catch (_) { return {}; }
  }

  function getEndpoint(group, name, params) {
    const endpoint = endpoints[group] && endpoints[group][name];
    if (!endpoint) throw new Error("Unknown API endpoint: " + group + "." + name);

    let url = endpoint.url;
    Object.keys(params || {}).forEach(function (key) {
      url = url.replace(new RegExp(":" + key + "\\b", "g"), encodeURIComponent(params[key]));
    });
    return { url: (config.API_BASE || "").replace(/\/$/, "") + url, method: endpoint.method.toUpperCase() };
  }

  function redirectToRateLimit(xhr, request) {
    if (/^\/429\/?$/.test(window.location.pathname)) return;
    const retryAfter = xhr.getResponseHeader ? xhr.getResponseHeader("Retry-After") : null;
    let retrySeconds = 0;
    if (retryAfter) {
      const numeric = Number(retryAfter);
      retrySeconds = Number.isFinite(numeric) && numeric >= 0
        ? Math.ceil(numeric)
        : Math.max(0, Math.ceil((Date.parse(retryAfter) - Date.now()) / 1000));
    }
    try {
      sessionStorage.setItem("taskTrackerRateLimit", JSON.stringify({
        retrySeconds,
        timestamp: Date.now(),
        request: request || null,
        returnTo: window.location.pathname + window.location.search
      }));
    } catch (_) {}
    window.location.replace("/429/");
  }

  function rawRequest(url, method, data) {
    const options = {
      url,
      method,
      dataType: "text",
      contentType: "application/json; charset=utf-8",
      xhrFields: { withCredentials: true },
      headers: { Accept: "application/json" }
    };
    if (data !== undefined && method !== "GET") options.data = JSON.stringify(data);

    const deferred = $.Deferred();
    $.ajax(options).done(function (body, status, xhr) {
      deferred.resolve(parseBody(body), status, xhr);
    }).fail(function (xhr, status, error) {
      xhr.responseJSON = parseBody(xhr.responseText);
      if (xhr.status === 429) redirectToRateLimit(xhr, { url, method, data });
      deferred.reject(xhr, status, error);
    });
    return deferred.promise();
  }

  function requestEndpoint(group, name, data, params, query) {
    const endpoint = getEndpoint(group, name, params);
    const url = endpoint.url + (query ? (endpoint.url.indexOf("?") === -1 ? "?" : "&") + query : "");
    return requestURL(url, endpoint.method, data);
  }

  function refresh() {
    if (refreshPromise) return refreshPromise;
    const endpoint = getEndpoint("auth", "refresh");
    const current = rawRequest(endpoint.url, endpoint.method);
    refreshPromise = current;
    current.done(function () { sessionVersion++; });
    current.always(function () { if (refreshPromise === current) refreshPromise = null; });
    return current;
  }

  function redirectToLogin() {
    if (document.body.classList.contains("dashboard-page") && !/^\/login\/?$/.test(window.location.pathname)) {
      window.location.replace("/login/");
    }
  }

  // Authenticated requests transparently refresh the session once after a 401.
  function requestURL(url, method, data, retry, originalVersion) {
    const deferred = $.Deferred();
    const versionAtStart = originalVersion == null ? sessionVersion : originalVersion;

    rawRequest(url, method, data).done(function (body, status, xhr) {
      deferred.resolve(body, status, xhr);
    }).fail(function (xhr, status, error) {
      if (xhr.status !== 401 || retry) {
        if (xhr.status === 401 && retry) redirectToLogin();
        deferred.reject(xhr, status, error);
        return;
      }

      const refreshTask = sessionVersion !== versionAtStart
        ? $.Deferred().resolve().promise()
        : refresh();

      refreshTask.done(function () {
        requestURL(url, method, data, true, sessionVersion)
          .done(function (body, retryStatus, retryXhr) { deferred.resolve(body, retryStatus, retryXhr); })
          .fail(function (retryXhr, retryStatus, retryError) {
            if (retryXhr.status === 401) redirectToLogin();
            deferred.reject(retryXhr, retryStatus, retryError);
          });
      }).fail(function () {
        redirectToLogin();
        deferred.reject(xhr, status, error);
      });
    });
    return deferred.promise();
  }

  function publicAuthRequest(name, data) {
    const endpoint = getEndpoint("auth", name);
    return rawRequest(endpoint.url, endpoint.method, data);
  }

  window.TaskTrackerAPI = {
    // Retained as a small generic entry point for auth endpoints.
    request: function (name, data) {
      if (name === "login" || name === "register" || name === "refresh") return publicAuthRequest(name, data);
      return requestEndpoint("auth", name, data);
    },
    register: data => publicAuthRequest("register", data),
    login: data => publicAuthRequest("login", data),
    logout: () => requestEndpoint("auth", "logout"),
    refresh: refresh,
    user: () => requestEndpoint("user", "current"),
    tasks: {
      list: type => requestEndpoint("tasks", "list", undefined, undefined, "type=" + encodeURIComponent(type)),
      create: payload => requestEndpoint("tasks", "create", payload),
      update: (id, payload) => requestEndpoint("tasks", "update", payload, { id }),
      remove: id => requestEndpoint("tasks", "remove", undefined, { id }),
      removeForce: id => requestEndpoint("tasks", "removeForce", { ids: [id] }),
      removeBulk: ids => requestEndpoint("tasks", "removeBulk", { ids }),
      restore: id => requestEndpoint("tasks", "restore", undefined, { id }),
      toggleCompletion: id => {
        if (id === undefined || id === null || id === "") {
          return $.Deferred().reject({ status: 0, responseJSON: { message: "Missing task ID" } }).promise();
        }
        return requestEndpoint("tasks", "toggleCompletion", undefined, { id });
      }
    }
  };
})(jQuery, window);
