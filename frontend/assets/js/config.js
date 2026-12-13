/**
 * Central API endpoint registry.
 * Keep every backend URL and HTTP method in this file.
 */
window.TASK_TRACKER_CONFIG = {
  API_BASE: "/api/v1",
  ENDPOINTS: {
    auth: {
      login:    { url: "/auth/login", method: "POST" },
      register: { url: "/auth/register", method: "POST" },
      logout:   { url: "/auth/logout", method: "POST" },
      refresh:  { url: "/auth/refresh", method: "POST" }
    },
    user: {
      current: { url: "/user/", method: "GET" }
    },
    tasks: {
      list:             { url: "/tasks/", method: "GET" },
      create:           { url: "/tasks/", method: "POST" },
      update:           { url: "/tasks/:id", method: "PATCH" },
      remove:           { url: "/tasks/:id", method: "DELETE" },
      removeForce:      { url: "/tasks/", method: "DELETE" },
      removeBulk:       { url: "/tasks/", method: "DELETE" },
      restore:          { url: "/tasks/:id/restore", method: "PATCH" },
      toggleCompletion:{ url: "/tasks/:id/toggle-completion", method: "PATCH" }
    }
  },
  AUTH_SUCCESS_URL: "/",
  SEND_CSRF_HEADER: false
};
