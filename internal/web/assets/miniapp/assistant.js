"use strict";

function createAssistant(root, api, status, locale, refreshTasks) {
  const say = (ru, en) => locale() === "ru" ? ru : en;
  const node = (tag, text, cls) => {
    const element = document.createElement(tag);
    if (text != null) element.textContent = text;
    if (cls) element.className = cls;
    return element;
  };
  const button = (text, fn, primary) => {
    const element = node("button", text, "button " + (primary ? "primary" : "secondary"));
    element.type = "button";
    element.onclick = fn;
    return element;
  };
  const row = (...elements) => {
    const el = node("div", null, "ai-row");
    el.append(...elements);
    return el;
  };
  function field(type, value, label, min, max) {
    const el = node("input");
    el.type = type;
    el.setAttribute("aria-label", label);
    el.placeholder = label;
    if (type === "checkbox") el.checked = value;
    else el.value = value;
    if (min != null) el.min = min;
    if (max != null) el.max = max;
    return el;
  }
  function labelled(label, input) {
    const el = node("label", label);
    el.append(input);
    return el;
  }
  function panel(title, open) {
    const el = node("details", null, "chart-panel");
    el.open = open;
    el.append(node("summary", title));
    root.append(el);
    return el;
  }
  function form(save) {
    const el = node("form", null, "add-form");
    el.onsubmit = event => {
      event.preventDefault();
      save();
    };
    return el;
  }
  const saveButton = () => node("button", say("Сохранить", "Save"), "button primary");
  const stamp = time => time.slice(0, 16).replace("T", " ");
  const range = item => stamp(item.start) + " – " + item.end.slice(11, 16);
  let request = 0;
  let saving = false;
  async function load() {
    const current = ++request;
    try {
      const data = await api("/api/assistant");
      if (current === request) render(data);
    } catch (error) {
      status(error.message);
    }
  }
  async function send(path, body, method = "POST") {
    if (saving) return;
    saving = true;
    root.setAttribute("aria-busy", "true");
    try {
      await api("/api/assistant/" + path, { method, body: JSON.stringify(body) });
      status("");
      if (path === "work" && body.action === "finish") await refreshTasks();
      else await load();
    } catch (error) {
      status(error.message);
    } finally {
      root.removeAttribute("aria-busy");
      saving = false;
    }
  }
  function settings(p, zone) {
    const section = panel(say("Доступность и уведомления", "Availability and notifications"), !p.windows?.length);
    const enabled = field("checkbox", p.enabled, "Telegram");
    const morning = field("time", p.morning, "AM");
    const evening = field("time", p.evening, "PM");
    const rest = field("number", p.rest, "", 0, 120);
    const limit = field("number", p.limit, "", 30, 1440);
    const session = field("number", p.session, "", 15, 1440);
    const preferred = node("select");
    const periods = { "": say("Любое время", "Any time"), morning: say("Утро", "Morning"),
      afternoon: say("День", "Afternoon"), evening: say("Вечер", "Evening") };
    for (const [key, label] of Object.entries(periods)) preferred.add(new Option(label, key));
    preferred.value = p.preferred;
    const windows = node("div");
    const days = say(["Пн","Вт","Ср","Чт","Пт","Сб","Вс"], ["Mon","Tue","Wed","Thu","Fri","Sat","Sun"]);
    function add(w) {
      const weekday = node("select");
      days.forEach((name, i) => weekday.add(new Option(name, i + 1)));
      weekday.value = w.day;
      const from = field("time", w.from, say("Начало","Start"));
      const to = field("time", w.to, say("Конец","End"));
      from.required = to.required = true;
      const line = row(weekday, from, to, button("×", () => line.remove()));
      windows.append(line);
    }
    for (const w of p.windows || []) add(w);
    const el = form(() => send("settings", {
      enabled: enabled.checked, morning: morning.value, evening: evening.value, preferred: preferred.value,
      rest: +rest.value, limit: +limit.value, session: +session.value,
      windows: Array.from(windows.children, line => {
        const [day, from, to] = line.children;
        return { day: +day.value, from: from.value, to: to.value };
      })
    }, "PUT"));
    el.append(node("p", say("Рабочие часы", "Working hours") + " · " + zone), windows,
      button(say("+ Интервал", "+ Window"), () => add({day: 1, from: "09:00", to: "18:00"})),
      labelled(say("Предпочтительное время", "Preferred time"), preferred),
      labelled(say("Перерыв, мин", "Break, min"), rest),
      labelled(say("Лимит на день, мин", "Daily limit, min"), limit),
      labelled(say("Максимум за сессию, мин", "Session limit, min"), session),
      row(enabled, node("span", say("Уведомления в Telegram", "Telegram notifications"))),
      labelled(say("Утренний анализ", "Morning review"), morning),
      labelled(say("Вечерний анализ", "Evening review"), evening), saveButton());
    section.append(el);
  }
  function taskCard(t, data) {
    const card = node("details", null, "ai-task");
    const info = t.title + " · " + t.actual + " / " + (t.estimate || "—") + " min";
    card.append(node("summary", info));
    const deadline = t.fixed ? say("Событие", "Event") : say("Срок", "Due");
    const priority = {high:say("Срочно","High"),medium:say("Обычная","Medium"),low:say("Низкая","Low")};
    card.append(node("div", priority[t.priority], "ai-details"));
    card.append(node("div", deadline + " · " + stamp(t.deadline) + " · " + t.category, "ai-details"));
    card.append(node("div", say("Осталось ", "Remaining ") + t.remaining + " min · " +
      say("Уверенность ", "Confidence ") + Math.round(t.confidence * 100) + "%", "ai-details"));
    for (const stage of t.stages || []) card.append(node("div", stage, "ai-details"));
    for (const b of data.blocks || []) {
      if (b.task === t.id) card.append(node("div", range(b), "ai-details"));
    }
    let lastAction;
    const work = (action, minutes = 0) => {
      if (!lastAction || lastAction.action !== action || lastAction.minutes !== minutes) {
        lastAction = {task: t.id, action, minutes, key: crypto.randomUUID()};
      }
      send("work", lastAction);
    };
    const minutes = field("number", "", say("Минуты", "Minutes"), 1, 43200);
    minutes.required = true;
    const manual = form(() => work("manual", +minutes.value));
    manual.append(row(minutes, node("button", say("Добавить время", "Log time"), "button secondary")));
    if (!t.running) card.append(manual);
    if (t.completed) return card;
    const controls = row();
    if (t.running) controls.append(button(say("Пауза","Pause"), () => work("pause"), true));
    else if (!t.blocked) controls.append(t.started ?
      button(say("Продолжить","Resume"), () => work("resume"), true) :
      button(say("Начать","Start"), () => work("start"), true));
    if (!t.blocked) controls.append(button(say("Завершить","Finish"), () => work("finish")));
    card.append(controls);
    const category = field("text", t.category, say("Категория","Category"));
    const estimate = field("number", t.estimate, "", 0, 43200);
    const complexity = field("number", t.complexity, "", 0, 5);
    const fixed = field("checkbox", t.fixed, say("Фиксированное событие","Fixed event"));
    const split = field("checkbox", t.splittable, say("Разделить","Split"));
    const depends = node("select");
    depends.multiple = true;
    for (const other of data.tasks) {
      if (other.id !== t.id) depends.add(new Option(other.title, other.id, false, t.depends.includes(other.id)));
    }
    const edit = form(() => send("task", {
      task: t.id, category: category.value, minutes: +estimate.value, complexity: +complexity.value,
      fixed: fixed.checked, splittable: split.checked,
      depends: Array.from(depends.selectedOptions, opt => +opt.value)
    }, "PUT"));
    edit.append(labelled(say("Категория","Category"), category),
      labelled(say("Оценка, мин (0 — авто)","Estimate, min (0 = auto)"), estimate),
      labelled(say("Сложность 0–5","Complexity 0–5"), complexity));
    if (t.can_fix) edit.append(row(fixed, node("span",say("Фиксированное событие","Fixed event"))));
    edit.append(row(split, node("span",say("Разрешить разделение","Allow splitting"))),
      labelled(say("Зависит от","Depends on"), depends), saveButton());
    const details = node("details");
    details.append(node("summary", say("Параметры задачи","Task settings")), edit);
    card.append(details);
    return card;
  }
  function recommendations(data) {
    const section = panel(say("Рекомендации","Recommendations"), true);
    section.append(button(say("Обновить план","Update plan"), () => send("analyze", {})));
    const history = node("details");
    history.append(node("summary", say("История","History")));
    const labels = {accepted: say("Принято","Accepted"), chosen: say("Другое время","Rescheduled"),
      rejected: say("Отклонено","Declined"), expired: say("Устарело","Expired")};
    for (const r of data.history || []) {
      const item = node("article", null, "ai-task");
      item.append(node("strong", range(r)), node("p", r.explanation));
      if (r.status !== "pending") {
        item.append(node("div", labels[r.status] + (r.status === "chosen" ? " · " + stamp(r.chosen) : "") +
          (r.reason ? " · " + r.reason : ""), "ai-details"));
        history.append(item);
        continue;
      }
      const reason = field("text", "", say("Причина отказа (по желанию)","Optional reason"));
      const at = field("datetime-local", r.start.slice(0,16), say("Другое время","Another time"));
      const decision = action => send("decision", {id: r.id, action, time: at.value,
        reason: action === "rejected" ? reason.value : ""});
      const extra = node("details");
      extra.append(node("summary", say("Изменить время или отклонить","Reschedule or decline")),
        row(at, button(say("Выбрать","Choose"), () => decision("chosen"))),
        row(reason, button(say("Отклонить","Decline"), () => decision("rejected"))));
      const why = button(say("Почему?","Why?"), async () => {
        why.disabled = true;
        try {
          const result = await api("/api/assistant/explain", {method:"POST", body:JSON.stringify({id:r.id})});
          item.querySelector("p").textContent = result.explanation;
        } catch (error) {
          status(error.message);
        } finally {
          why.disabled = false;
        }
      });
      item.append(row(button(say("Принять","Accept"), () => decision("accepted"), true), why), extra);
      section.append(item);
    }
    section.append(history);
  }
  function memory(data) {
    const section = panel(say("Память ассистента","Assistant memory"), false);
    function entry(m) {
      const name = field("text", m.name, say("Предпочтение","Preference"));
      const value = field("text", m.value, say("Значение","Value"));
      name.required = value.required = true;
      name.readOnly = !!m.name;
      const el = form(() => send("memory", {name: name.value, value: value.value}, "PUT"));
      if (m.name) el.append(node("span", m.confirmed ? say("Подтверждено","Confirmed") :
        say("Наблюдений ","Observations ") + m.observations + " · " + Math.round(m.confidence * 100) + "%"));
      el.append(name, value, saveButton());
      if (m.name) el.append(button(say("Удалить","Delete"), () => send("memory", {name:m.name}, "DELETE")));
      section.append(el);
    }
    for (const item of data.memory || []) entry(item);
    entry({name:"", value:""});
  }
  function render(data) {
    root.replaceChildren();
    settings(data.settings, data.zone);
    recommendations(data);
    const week = panel(say("Нагрузка на семь дней","Seven-day workload"), true);
    week.append(node("div",say("Нагрузка / доступно, мин","Workload / available, min"),"ai-details"));
    for (const day of data.days) {
      const line = node("div",null,"ai-day");
      const meter = node("meter");
      meter.max = Math.max(1,day.capacity);
      meter.value = day.load;
      meter.high = meter.max * .9;
      line.append(node("span",day.date.slice(5)), meter,
        node("strong", day.load + " / " + day.capacity, day.overloaded ? "ai-warn" : ""));
      week.append(line);
    }
    const tasks = panel(say("Задачи и время","Tasks and time"), true);
    tasks.append(node("div",say("Факт / оценка, мин","Actual / estimate, min"),"ai-details"));
    const reasons = {capacity: say("Не хватает времени","Insufficient time"), dependency: say("Зависимость","Dependency"),
      overdue: say("Просрочено","Overdue"), estimate: say("Нужна оценка","Estimate required")};
    for (const t of data.tasks || []) {
      const risk = data.risks?.find(r => r.task === t.id);
      if (risk) tasks.append(node("div",reasons[risk.reason] + (risk.missing ? " · " + risk.missing + " min" : ""), "ai-warn"));
      tasks.append(taskCard(t,data));
    }
    const stats = panel(say("Статистика за год","Annual statistics"), false);
    for (const st of data.stats || []) {
      stats.append(node("strong", [st.category, st.period].filter(Boolean).join(" · ")));
      stats.append(node("p", say("Задач ","Tasks ") + st.count + " · " + say("Среднее ","Mean ") + st.mean +
        " min · " + say("Медиана ","Median ") + st.median + " min · " + say("Превышение ","Overrun ") +
        Math.round(st.overrun*100) + "% · " + say("Переносы ","Moved ") + Math.round(st.moves*100) + "%","ai-details"));
    }
    memory(data);
  }
  return load;
}
