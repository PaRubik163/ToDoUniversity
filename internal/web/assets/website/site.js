(function () {
  const messages = {
    en: {
      tasks: "Tasks", login: "Sign in", register: "Create account", email: "Email", password: "Password",
      language: "Language", auth: "Account access", show: "Show", hide: "Hide", minimum: "At least 8 characters",
      loginHeading: "Welcome back", registerHeading: "Create your account",
      loginSubtitle: "Sign in to keep planning.", registerSubtitle: "Create an account to keep your tasks in one place.",
      credentials: "Check your email and password.", conflict: "This email is already registered.",
      invalid: "Enter a valid email and a password between 8 and 72 bytes.",
      limited: "Too many attempts. Try again later.", failed: "Could not complete the request. Please try again."
    },
    ru: {
      tasks: "Задачи", login: "Войти", register: "Создать аккаунт", email: "Электронная почта", password: "Пароль",
      language: "Язык", auth: "Авторизация", show: "Показать", hide: "Скрыть", minimum: "Минимум 8 символов",
      loginHeading: "С возвращением", registerHeading: "Создайте аккаунт",
      loginSubtitle: "Войдите, чтобы продолжить планировать.", registerSubtitle: "Создайте аккаунт, чтобы ваши задачи были под рукой.",
      credentials: "Проверьте email и пароль.", conflict: "Этот email уже зарегистрирован.",
      invalid: "Введите корректный email и пароль длиной от 8 до 72 байт.",
      limited: "Слишком много попыток. Попробуйте позже.", failed: "Не удалось выполнить запрос. Попробуйте ещё раз."
    }
  };
  const get = id => document.getElementById(id);
  const selector = get("auth-language");
  const password = get("password");
  const toggle = get("toggle-password");
  const submit = get("submit");
  const preferred = localStorage.getItem("account_language") || navigator.language;
  let language = /^ru\b/i.test(preferred) ? "ru" : "en";
  let mode = "login";
  let errorKey = "";

  function render() {
    const copy = messages[language];
    document.documentElement.lang = language;
    document.title = copy.tasks + " — " + copy[mode];
    selector.value = language;
    selector.setAttribute("aria-label", copy.language);
    document.querySelector("nav").setAttribute("aria-label", copy.auth);
    document.querySelectorAll("[data-copy]").forEach(el => { el.textContent = copy[el.dataset.copy]; });
    document.querySelectorAll("[data-mode]").forEach(tab => {
      const active = tab.dataset.mode === mode;
      tab.classList.toggle("active", active);
      tab.setAttribute("aria-pressed", String(active));
    });
    get("heading").textContent = copy[mode + "Heading"];
    get("subheading").textContent = copy[mode + "Subtitle"];
    password.autocomplete = mode === "login" ? "current-password" : "new-password";
    password.placeholder = copy.minimum;
    toggle.textContent = password.type === "password" ? copy.show : copy.hide;
    toggle.setAttribute("aria-pressed", String(password.type === "text"));
    submit.textContent = copy[mode];
    get("error").textContent = copy[errorKey] || "";
  }

  function openTasks(tokens, replace) {
    localStorage.setItem("access_token", tokens.access_token);
    localStorage.setItem("telegram_linked", String(tokens.telegram_linked));
    if (replace) location.replace("/tasks");
    else location.assign("/tasks");
  }

  selector.addEventListener("change", () => {
    language = selector.value;
    localStorage.setItem("account_language", language);
    render();
  });
  document.querySelectorAll("[data-mode]").forEach(tab => tab.addEventListener("click", () => {
    mode = tab.dataset.mode;
    errorKey = "";
    render();
  }));
  toggle.addEventListener("click", () => {
    password.type = password.type === "password" ? "text" : "password";
    render();
  });
  get("auth-form").addEventListener("submit", async event => {
    event.preventDefault();
    errorKey = "";
    render();
    submit.disabled = true;
    try {
      const response = await fetch("/api/auth/" + mode, {
        method: "POST",
        headers: {"Content-Type": "application/json"},
        body: JSON.stringify({email: get("email").value, password: password.value, language})
      });
      if (response.ok) openTasks(await response.json(), false);
      else errorKey = ({400: "invalid", 401: "credentials", 409: "conflict", 429: "limited"})[response.status] || "failed";
    } catch {
      errorKey = "failed";
    } finally {
      submit.disabled = false;
      render();
    }
  });
  render();
  fetch("/api/auth/refresh", {method: "POST", credentials: "same-origin"})
    .then(response => response.ok ? response.json() : null)
    .then(tokens => { if (tokens) openTasks(tokens, true); })
    .catch(() => {});
})();
