(function () {
  "use strict";

  const translations = {
    ru: {
      appTitle: "Задания", settingsAria: "Настройки", addTaskAria: "Добавить задание",
      settingsTitle: "Настройки", reminderDaysLabel: "Напоминать за", days14: "14 дней", days7: "7 дней", days3: "3 дня", days1: "1 день",
      reminderTimesLabel: "Время напоминаний каждый день", addReminderTime: "Добавить время", removeReminderTime: "Удалить время", languageLabel: "Язык",
      designLabel: "Оформление", designClassic: "Обычное",
      cancel: "Отмена", save: "Сохранить", saveChanges: "Сохранить изменения",
      newTask: "Новое задание", subject: "Предмет", subjectPlaceholder: "Необязательно: например, математика",
      task: "Задание", taskPlaceholder: "Практическая 1", deadline: "Дедлайн",
      priorityLabel: "Важность", priorityLow: "Низкая", priorityMedium: "Обычная", priorityHigh: "Срочная", recurrenceLabel: "Повтор", recurrenceNone: "Не повторять", recurrenceDaily: "Каждый день", recurrenceWeekly: "Каждую неделю", recurrenceDaysLabel: "Дни недели", recurrenceChooseDay: "Выберите хотя бы один день недели.", weekdayMonday: "Пн", weekdayTuesday: "Вт", weekdayWednesday: "Ср", weekdayThursday: "Чт", weekdayFriday: "Пт", weekdaySaturday: "Сб", weekdaySunday: "Вс", recurrenceMonthly: "Каждый месяц", recurrenceBadge: "Повторяется", noteLabel: "Заметка", notePlaceholder: "Дополнительные детали", priorityFilterAria: "Фильтр по важности", filterAllPriorities: "Любая важность", noteFilterPlaceholder: "Поиск по заметкам", archive: "Архив", noArchive: "Архив пока пуст.", doneOnTime: "Выполнено в срок",
      sectionsAria: "Разделы заданий", uncompleted: "Несделанные", completed: "Сделанные",
      overdue: "Просроченные", analytics: "Аналитика", previousMonth: "Предыдущий месяц",
      nextMonth: "Следующий месяц", analyticsMonth: "Месяц аналитики", doneThisWeek: "Сделано за неделю",
      doneThisMonth: "Сделано за месяц", uncompletedTotal: "Несделано всего", overdueTotal: "Просрочено",
      currentWeek: "Текущая неделя", loading: "Загрузка…",
      openTelegram: "Откройте это приложение через Telegram, чтобы увидеть свои задания.",
      fillAll: "Заполните все поля.", timeRequired: "Укажите хотя бы одно время и выберите интервал.",
      loadTasksError: "Не удалось загрузить список: ", loadAnalyticsError: "Не удалось загрузить аналитику: ",
      deleteError: "Не удалось удалить: ", statusError: "Не удалось изменить статус: ",
      deleteConfirm: "Удалить это задание?", noCompleted: "Пока нет сделанных заданий.",
      noOverdue: "Просроченных заданий нет.", noUncompleted: "Несделанных заданий нет. Нажмите «+», чтобы добавить.",
      editTask: "Редактирование задания №{id}", doneDate: "Сделано: {date}", done: "Сделано",
      undoDone: "Вернуть в несделанные", markDone: "Отметить сделанным", overdueBy: "просрочено на {days} {unit}",
      editTaskAria: "Редактировать", deleteTaskAria: "Удалить", moveUp: "Поднять выше", moveDown: "Опустить ниже",
      dueToday: "срок сегодня", daysLeft: "осталось {days} {unit}", dayUnit: "дней", dayUnitOne: "день", dayUnitFew: "дня",
      weekRange: "Неделя: {from} — {to}", monthGraphTitle: "Выполнено по дням — {month}",
      weekChartAria: "Выполненные задания за текущую неделю", monthChartAria: "Выполненные задания за выбранный месяц",
      chartCount: "{date}: {count}", dayTasksTitle: "Выполнено {date}", noDayTasks: "В этот день ничего не выполнено.", completedTask: "Задание", completedEvent: "Событие", restoreTask: "Вернуть в несделанные", eventHourUnit: "\u0447\u0430\u0441.",
      calendar: "Календарь", newEvent: "\u041d\u043e\u0432\u043e\u0435 \u0441\u043e\u0431\u044b\u0442\u0438\u0435", editEvent: "\u0418\u0437\u043c\u0435\u043d\u0438\u0442\u044c \u0441\u043e\u0431\u044b\u0442\u0438\u0435", eventTitle: "\u0421\u043e\u0431\u044b\u0442\u0438\u0435", eventDateTime: "\u0414\u0430\u0442\u0430 \u0438 \u0432\u0440\u0435\u043c\u044f", remindHours: "\u041d\u0430\u043f\u043e\u043c\u043d\u0438\u0442\u044c \u0437\u0430 (\u0447\u0430\u0441\u043e\u0432)", eventsForDay: "\u0421\u043e\u0431\u044b\u0442\u0438\u044f \u0434\u043d\u044f", addEvent: "+ \u0421\u043e\u0431\u044b\u0442\u0438\u0435", noEvents: "\u041d\u0430 \u044d\u0442\u0443 \u0434\u0430\u0442\u0443 \u0441\u043e\u0431\u044b\u0442\u0438\u0439 \u043d\u0435\u0442.", eventDelete: "\u0423\u0434\u0430\u043b\u0438\u0442\u044c \u044d\u0442\u043e \u0441\u043e\u0431\u044b\u0442\u0438\u0435?", eventError: "\u041d\u0435 \u0443\u0434\u0430\u043b\u043e\u0441\u044c \u0441\u043e\u0445\u0440\u0430\u043d\u0438\u0442\u044c: ", eventDone: "\u0413\u043e\u0442\u043e\u0432\u043e", eventUndo: "\u0412\u0435\u0440\u043d\u0443\u0442\u044c", noReminder: "\u0411\u0435\u0437 \u043d\u0430\u043f\u043e\u043c\u0438\u043d\u0430\u043d\u0438\u044f"
    },
    en: {
      appTitle: "Tasks", settingsAria: "Settings", addTaskAria: "Add task",
      settingsTitle: "Settings", reminderDaysLabel: "Remind me", days14: "14 days before", days7: "7 days before", days3: "3 days before", days1: "1 day before",
      reminderTimesLabel: "Reminder times each day", addReminderTime: "Add time", removeReminderTime: "Remove time", languageLabel: "Language",
      designLabel: "Appearance", designClassic: "Default",
      cancel: "Cancel", save: "Save", saveChanges: "Save changes",
      newTask: "New task", subject: "Subject (optional)", subjectPlaceholder: "For example, mathematics (optional)",
      task: "Task", taskPlaceholder: "Assignment 1", deadline: "Deadline",
      priorityLabel: "Priority", priorityLow: "Low", priorityMedium: "Normal", priorityHigh: "Urgent", recurrenceLabel: "Repeat", recurrenceNone: "Does not repeat", recurrenceDaily: "Every day", recurrenceWeekly: "Every week", recurrenceDaysLabel: "Days of the week", recurrenceChooseDay: "Choose at least one weekday.", weekdayMonday: "Mon", weekdayTuesday: "Tue", weekdayWednesday: "Wed", weekdayThursday: "Thu", weekdayFriday: "Fri", weekdaySaturday: "Sat", weekdaySunday: "Sun", recurrenceMonthly: "Every month", recurrenceBadge: "Repeats", noteLabel: "Note", notePlaceholder: "Extra details", priorityFilterAria: "Filter by priority", filterAllPriorities: "Any priority", noteFilterPlaceholder: "Search notes", archive: "Archive", noArchive: "The archive is empty.", doneOnTime: "Completed on time",
      sectionsAria: "Task sections", uncompleted: "To do", completed: "Done",
      overdue: "Overdue", analytics: "Analytics", previousMonth: "Previous month",
      nextMonth: "Next month", analyticsMonth: "Analytics month", doneThisWeek: "Done this week",
      doneThisMonth: "Done this month", uncompletedTotal: "To do", overdueTotal: "Overdue",
      currentWeek: "Current week", loading: "Loading…",
      openTelegram: "Open this app through Telegram to see your tasks.",
      fillAll: "Please fill in every field.", timeRequired: "Choose at least one time and one interval.",
      loadTasksError: "Could not load tasks: ", loadAnalyticsError: "Could not load analytics: ",
      deleteError: "Could not delete task: ", statusError: "Could not update task: ",
      deleteConfirm: "Delete this task?", noCompleted: "No completed tasks yet.",
      noOverdue: "There are no overdue tasks.", noUncompleted: "No tasks to do. Tap “+” to add one.",
      editTask: "Edit task №{id}", doneDate: "Completed: {date}", done: "Completed",
      undoDone: "Move back to to do", markDone: "Mark as done", overdueBy: "overdue by {days} {unit}",
      editTaskAria: "Edit task", deleteTaskAria: "Delete task", moveUp: "Move up", moveDown: "Move down",
      dueToday: "due today", daysLeft: "{days} {unit} left", dayUnit: "days", dayUnitOne: "day", dayUnitFew: "days",
      weekRange: "Week: {from} — {to}", monthGraphTitle: "Completed by day — {month}",
      weekChartAria: "Tasks completed this week", monthChartAria: "Tasks completed in selected month",
      chartCount: "{date}: {count}", dayTasksTitle: "Completed {date}", noDayTasks: "Nothing was completed on this day.", completedTask: "Task", completedEvent: "Event", restoreTask: "Move back to to do", eventHourUnit: "h", calendar: "Calendar", newEvent: "New event", editEvent: "Edit event", eventTitle: "Event", eventDateTime: "Date and time", remindHours: "Remind me (hours before)", eventsForDay: "Events for this day", addEvent: "+ Event", noEvents: "No events on this date.", eventDelete: "Delete this event?", eventError: "Could not save event: ", eventDone: "Done", eventUndo: "Undo", noReminder: "No reminder"
    },
    zh: {
      appTitle: "任务", settingsAria: "设置", addTaskAria: "添加任务", settingsTitle: "设置", reminderDaysLabel: "提前提醒",
      days14: "提前14天", days7: "提前7天", days3: "提前3天", days1: "提前1天", reminderTimesLabel: "每日提醒时间",
      addReminderTime: "添加时间", removeReminderTime: "删除时间", languageLabel: "语言", designLabel: "外观", designClassic: "经典",
      cancel: "取消", save: "保存", saveChanges: "保存更改", newTask: "新任务", subject: "课程", subjectPlaceholder: "软件开发",
      task: "任务", taskPlaceholder: "作业1", deadline: "截止日期", sectionsAria: "任务分类", uncompleted: "待办", completed: "已完成",
      overdue: "已逾期", analytics: "统计", previousMonth: "上个月", nextMonth: "下个月", analyticsMonth: "统计月份",
      doneThisWeek: "本周完成", doneThisMonth: "本月完成", uncompletedTotal: "待办总数", overdueTotal: "逾期总数", currentWeek: "本周",
      loading: "加载中…", openTelegram: "请通过 Telegram 打开应用以查看任务。", fillAll: "请填写所有字段。", timeRequired: "请至少选择一个提醒时间。",
      loadTasksError: "无法加载任务：", loadAnalyticsError: "无法加载统计：", deleteError: "无法删除：", statusError: "无法更新状态：",
      deleteConfirm: "确定删除此任务吗？", noCompleted: "还没有已完成的任务。", noOverdue: "没有逾期任务。", noUncompleted: "没有待办任务。点击“+”添加。",
      editTask: "编辑任务 №{id}", doneDate: "完成于：{date}", done: "已完成", undoDone: "移回待办", markDone: "标记为完成",
      overdueBy: "逾期 {days}{unit}", editTaskAria: "编辑任务", deleteTaskAria: "删除任务", dueToday: "今天截止", daysLeft: "还剩 {days}{unit}",
      dayUnit: "天", dayUnitOne: "天", dayUnitFew: "天", weekRange: "本周：{from} — {to}", monthGraphTitle: "每日完成情况 — {month}",
      weekChartAria: "本周完成的任务", monthChartAria: "所选月份完成的任务", chartCount: "{date}：{count}"
    },
    es: {
      appTitle: "Tareas", settingsAria: "Ajustes", addTaskAria: "Añadir tarea", settingsTitle: "Ajustes", reminderDaysLabel: "Avisar con",
      days14: "14 días antes", days7: "7 días antes", days3: "3 días antes", days1: "1 día antes", reminderTimesLabel: "Hora diaria de los avisos",
      addReminderTime: "Añadir hora", removeReminderTime: "Quitar hora", languageLabel: "Idioma", designLabel: "Apariencia", designClassic: "Clásico",
      cancel: "Cancelar", save: "Guardar", saveChanges: "Guardar cambios", newTask: "Nueva tarea", subject: "Asignatura", subjectPlaceholder: "Desarrollo de software",
      task: "Tarea", taskPlaceholder: "Práctica 1", deadline: "Fecha límite", sectionsAria: "Secciones de tareas", uncompleted: "Pendientes", completed: "Completadas",
      overdue: "Atrasadas", analytics: "Estadísticas", previousMonth: "Mes anterior", nextMonth: "Mes siguiente", analyticsMonth: "Mes de estadísticas",
      doneThisWeek: "Completadas esta semana", doneThisMonth: "Completadas este mes", uncompletedTotal: "Pendientes", overdueTotal: "Atrasadas", currentWeek: "Esta semana",
      loading: "Cargando…", openTelegram: "Abre esta aplicación desde Telegram para ver tus tareas.", fillAll: "Completa todos los campos.", timeRequired: "Elige al menos una hora de aviso.",
      loadTasksError: "No se pudieron cargar las tareas: ", loadAnalyticsError: "No se pudieron cargar las estadísticas: ", deleteError: "No se pudo eliminar: ", statusError: "No se pudo actualizar el estado: ",
      deleteConfirm: "¿Eliminar esta tarea?", noCompleted: "Aún no hay tareas completadas.", noOverdue: "No hay tareas atrasadas.", noUncompleted: "No hay tareas pendientes. Pulsa «+» para añadir una.",
      editTask: "Editar tarea n.º {id}", doneDate: "Completada: {date}", done: "Completada", undoDone: "Volver a pendientes", markDone: "Marcar como completada",
      overdueBy: "con {days} {unit} de retraso", editTaskAria: "Editar tarea", deleteTaskAria: "Eliminar tarea", dueToday: "vence hoy", daysLeft: "quedan {days} {unit}",
      dayUnit: "días", dayUnitOne: "día", dayUnitFew: "días", weekRange: "Semana: {from} — {to}", monthGraphTitle: "Tareas completadas por día — {month}",
      weekChartAria: "Tareas completadas esta semana", monthChartAria: "Tareas completadas en el mes seleccionado", chartCount: "{date}: {count}"
    },
    ar: {
      appTitle: "المهام", settingsAria: "الإعدادات", addTaskAria: "إضافة مهمة", settingsTitle: "الإعدادات", reminderDaysLabel: "التذكير قبل",
      days14: "قبل 14 يومًا", days7: "قبل 7 أيام", days3: "قبل 3 أيام", days1: "قبل يوم", reminderTimesLabel: "وقت التذكير اليومي",
      addReminderTime: "إضافة وقت", removeReminderTime: "حذف الوقت", languageLabel: "اللغة", designLabel: "المظهر", designClassic: "كلاسيكي",
      cancel: "إلغاء", save: "حفظ", saveChanges: "حفظ التغييرات", newTask: "مهمة جديدة", subject: "المادة", subjectPlaceholder: "تطوير البرمجيات",
      task: "المهمة", taskPlaceholder: "واجب 1", deadline: "الموعد النهائي", sectionsAria: "أقسام المهام", uncompleted: "قيد الإنجاز", completed: "مكتملة",
      overdue: "متأخرة", analytics: "الإحصاءات", previousMonth: "الشهر السابق", nextMonth: "الشهر التالي", analyticsMonth: "شهر الإحصاءات",
      doneThisWeek: "المكتمل هذا الأسبوع", doneThisMonth: "المكتمل هذا الشهر", uncompletedTotal: "المهام المتبقية", overdueTotal: "المهام المتأخرة", currentWeek: "هذا الأسبوع",
      loading: "جارٍ التحميل…", openTelegram: "افتح التطبيق من Telegram لعرض مهامك.", fillAll: "يرجى ملء جميع الحقول.", timeRequired: "اختر وقت تذكير واحدًا على الأقل.",
      loadTasksError: "تعذر تحميل المهام: ", loadAnalyticsError: "تعذر تحميل الإحصاءات: ", deleteError: "تعذر الحذف: ", statusError: "تعذر تحديث الحالة: ",
      deleteConfirm: "هل تريد حذف هذه المهمة؟", noCompleted: "لا توجد مهام مكتملة بعد.", noOverdue: "لا توجد مهام متأخرة.", noUncompleted: "لا توجد مهام قيد الإنجاز. اضغط «+» لإضافة مهمة.",
      editTask: "تعديل المهمة رقم {id}", doneDate: "اكتملت: {date}", done: "مكتملة", undoDone: "إعادتها إلى المهام الجارية", markDone: "وضع علامة مكتملة",
      overdueBy: "متأخرة {days} {unit}", editTaskAria: "تعديل المهمة", deleteTaskAria: "حذف المهمة", dueToday: "موعدها اليوم", daysLeft: "متبقي {days} {unit}",
      dayUnit: "أيام", dayUnitOne: "يوم", dayUnitFew: "أيام", weekRange: "الأسبوع: {from} — {to}", monthGraphTitle: "المهام المكتملة يوميًا — {month}",
      weekChartAria: "المهام المكتملة هذا الأسبوع", monthChartAria: "المهام المكتملة في الشهر المحدد", chartCount: "{date}: {count}"
    },
    hy: {
      appTitle: "Առաջադրանքներ", settingsAria: "Կարգավորումներ", addTaskAria: "Ավելացնել առաջադրանք", settingsTitle: "Կարգավորումներ", reminderDaysLabel: "Հիշեցնել առաջ",
      days14: "14 օր առաջ", days7: "7 օր առաջ", days3: "3 օր առաջ", days1: "1 օր առաջ", reminderTimesLabel: "Ամենօրյա հիշեցման ժամերը",
      addReminderTime: "Ավելացնել ժամ", removeReminderTime: "Հեռացնել ժամը", languageLabel: "Լեզու", designLabel: "Տեսք", designClassic: "Դասական",
      cancel: "Չեղարկել", save: "Պահպանել", saveChanges: "Պահպանել փոփոխությունները", newTask: "Նոր առաջադրանք", subject: "Առարկա", subjectPlaceholder: "Ծրագրային ապահովման մշակում",
      task: "Առաջադրանք", taskPlaceholder: "Գործնական աշխատանք 1", deadline: "Վերջնաժամկետ", sectionsAria: "Առաջադրանքների բաժիններ", uncompleted: "Չկատարված", completed: "Կատարված",
      overdue: "Ժամկետանց", analytics: "Վիճակագրություն", previousMonth: "Նախորդ ամիս", nextMonth: "Հաջորդ ամիս", analyticsMonth: "Վիճակագրության ամիս",
      doneThisWeek: "Կատարված այս շաբաթ", doneThisMonth: "Կատարված այս ամիս", uncompletedTotal: "Չկատարված ընդհանուր", overdueTotal: "Ժամկետանց ընդհանուր", currentWeek: "Այս շաբաթ",
      loading: "Բեռնվում է…", openTelegram: "Առաջադրանքները տեսնելու համար բացեք հավելվածը Telegram-ում։", fillAll: "Լրացրեք բոլոր դաշտերը։", timeRequired: "Ընտրեք առնվազն մեկ հիշեցման ժամ։",
      loadTasksError: "Չհաջողվեց բեռնել առաջադրանքները․ ", loadAnalyticsError: "Չհաջողվեց բեռնել վիճակագրությունը․ ", deleteError: "Չհաջողվեց ջնջել․ ", statusError: "Չհաջողվեց փոխել կարգավիճակը․ ",
      deleteConfirm: "Ջնջե՞լ այս առաջադրանքը։", noCompleted: "Կատարված առաջադրանքներ դեռ չկան։", noOverdue: "Ժամկետանց առաջադրանքներ չկան։", noUncompleted: "Չկատարված առաջադրանքներ չկան։ Սեղմեք «+»՝ ավելացնելու համար։",
      editTask: "Խմբագրել առաջադրանք №{id}", doneDate: "Կատարված է՝ {date}", done: "Կատարված է", undoDone: "Վերադարձնել չկատարվածների մեջ", markDone: "Նշել որպես կատարված",
      overdueBy: "ուշացել է {days} {unit}-ով", editTaskAria: "Խմբագրել առաջադրանքը", deleteTaskAria: "Ջնջել առաջադրանքը", dueToday: "ժամկետը այսօր է", daysLeft: "մնացել է {days} {unit}",
      dayUnit: "օր", dayUnitOne: "օր", dayUnitFew: "օր", weekRange: "Շաբաթ՝ {from} — {to}", monthGraphTitle: "Օրվա ընթացքում կատարված — {month}",
      weekChartAria: "Այս շաբաթ կատարված առաջադրանքները", monthChartAria: "Ընտրված ամսում կատարված առաջադրանքները", chartCount: "{date}՝ {count}"
    }
  };
  const colorSchemeTranslations = {
    ru: ["Тема", "Системная", "Светлая", "Тёмная"],
    en: ["Theme", "System", "Light", "Dark"],
    zh: ["主题", "跟随系统", "浅色", "深色"],
    es: ["Tema", "Sistema", "Claro", "Oscuro"],
    ar: ["السمة", "النظام", "فاتحة", "داكنة"],
    hy: ["Թեմա", "Համակարգային", "Բաց", "Մուգ"]
  };
  Object.keys(colorSchemeTranslations).forEach(function (locale) {
    ["colorSchemeLabel", "colorSchemeSystem", "colorSchemeLight", "colorSchemeDark"].forEach(function (key, index) {
      translations[locale][key] = colorSchemeTranslations[locale][index];
    });
  });
  const extraCalendarTranslations = {
    ru: { eventReminderAt: "Когда напомнить (необязательно)", reminderAtDisplay: "напоминание {date} в {time}" },
    en: { eventReminderAt: "Reminder date and time (optional)", reminderAtDisplay: "reminder {date} at {time}" },
    zh: { calendar: "日历", newEvent: "新事件", editEvent: "编辑事件", eventTitle: "事件", eventDateTime: "日期和时间", eventReminderAt: "提醒日期和时间（可选）", reminderAtDisplay: "提醒：{date} {time}", remindHours: "提前提醒（小时）", eventsForDay: "当天事件", addEvent: "+ 事件", noEvents: "这一天没有事件。", eventDelete: "删除此事件？", eventError: "保存失败：", eventDone: "完成", eventUndo: "撤销", noReminder: "不提醒", eventHourUnit: "小时" },
    es: { calendar: "Calendario", newEvent: "Nuevo evento", editEvent: "Editar evento", eventTitle: "Evento", eventDateTime: "Fecha y hora", eventReminderAt: "Fecha y hora del aviso (opcional)", reminderAtDisplay: "aviso {date} a las {time}", remindHours: "Avisar con (horas de antelación)", eventsForDay: "Eventos del día", addEvent: "+ Evento", noEvents: "No hay eventos en esta fecha.", eventDelete: "¿Eliminar este evento?", eventError: "No se pudo guardar: ", eventDone: "Hecho", eventUndo: "Deshacer", noReminder: "Sin aviso", eventHourUnit: "h" },
    ar: { calendar: "التقويم", newEvent: "حدث جديد", editEvent: "تعديل الحدث", eventTitle: "الحدث", eventDateTime: "التاريخ والوقت", eventReminderAt: "تاريخ ووقت التذكير (اختياري)", reminderAtDisplay: "تذكير {date} الساعة {time}", remindHours: "التذكير قبل (ساعات)", eventsForDay: "أحداث اليوم", addEvent: "+ حدث", noEvents: "لا توجد أحداث في هذا التاريخ.", eventDelete: "هل تريد حذف هذا الحدث؟", eventError: "تعذر الحفظ: ", eventDone: "تم", eventUndo: "تراجع", noReminder: "بدون تذكير", eventHourUnit: "س" },
    hy: { calendar: "Օրացույց", newEvent: "Նոր իրադարձություն", editEvent: "Խմբագրել իրադարձությունը", eventTitle: "Իրադարձություն", eventDateTime: "Ամսաթիվ և ժամ", eventReminderAt: "Հիշեցման ամսաթիվը և ժամը (ըստ ցանկության)", reminderAtDisplay: "հիշեցում՝ {date}, ժամը {time}", remindHours: "Հիշեցնել (ժամ առաջ)", eventsForDay: "Օրվա իրադարձությունները", addEvent: "+ Իրադարձություն", noEvents: "Այս օրը իրադարձություններ չկան։", eventDelete: "Ջնջե՞լ իրադարձությունը։", eventError: "Չհաջողվեց պահպանել․ ", eventDone: "Կատարված է", eventUndo: "Հետարկել", noReminder: "Առանց հիշեցման", eventHourUnit: "ժ" }
  };
  Object.keys(extraCalendarTranslations).forEach(function (locale) {
    Object.assign(translations[locale], extraCalendarTranslations[locale]);
  });
  const rescheduleTranslations = { ru: "Перенести задачу", en: "Reschedule task", zh: "重新安排任务", es: "Reprogramar tarea", ar: "إعادة جدولة المهمة", hy: "Տեղափոխել առաջադրանքը" };
  Object.keys(rescheduleTranslations).forEach(function (locale) { translations[locale].rescheduleTask = rescheduleTranslations[locale]; });
  Object.keys(translations).forEach(function (locale) { translations[locale].designLiquid = "Liquid Glass"; });
  const scheduleTranslations = {
    ru: { makePermanent: "Сделать постоянной", permanentSchedule: "Расписание", scheduleStartMonth: "Начиная с месяца", scheduleHelp: "Выберите дни и время для каждого дня. Задачи создаются с 1-го до 1-го следующего месяца и автоматически продлеваются.", scheduleReminder: "Напомнить перед каждой задачей", remindAtStart: "В момент начала", remind15: "За 15 минут", remind30: "За 30 минут", remind60: "За час", remindDay: "За день", permanentTasks: "Постоянные задачи", stopSchedule: "Остановить повторы", stopScheduleConfirm: "Остановить это расписание? Будущие невыполненные записи будут удалены. Прошедшие и выполненные сохранятся.", scheduleChooseDay: "Выберите хотя бы один день и укажите время для каждого выбранного дня.", scheduleFrom: "С {month} · продлевается каждый месяц", scheduleOccurrence: "По постоянному расписанию" },
    en: { makePermanent: "Make recurring", permanentSchedule: "Schedule", scheduleStartMonth: "Starting month", scheduleHelp: "Choose weekdays and a separate time for each. Events cover the 1st through the end of each month and renew automatically.", scheduleReminder: "Remind me before each task", remindAtStart: "At the start", remind15: "15 minutes before", remind30: "30 minutes before", remind60: "1 hour before", remindDay: "1 day before", permanentTasks: "Recurring tasks", stopSchedule: "Stop repeating", stopScheduleConfirm: "Stop this schedule? Future unfinished events will be removed. Past and completed events will be kept.", scheduleChooseDay: "Choose at least one weekday and a time for every selected day.", scheduleFrom: "From {month} · renews monthly", scheduleOccurrence: "Recurring schedule" },
    zh: { makePermanent: "设为重复任务", permanentSchedule: "时间安排", scheduleStartMonth: "开始月份", scheduleHelp: "选择星期和各自的时间。每月从1日安排到月底，并自动续排。", scheduleReminder: "每次任务前提醒", remindAtStart: "开始时", remind15: "提前15分钟", remind30: "提前30分钟", remind60: "提前1小时", remindDay: "提前1天", permanentTasks: "重复任务", stopSchedule: "停止重复", stopScheduleConfirm: "停止此安排？将删除未来未完成的事件，保留过去和已完成的事件。", scheduleChooseDay: "请至少选择一天，并为每个选定的星期设置时间。", scheduleFrom: "从{month}开始 · 每月自动续排", scheduleOccurrence: "重复安排" },
    es: { makePermanent: "Hacer recurrente", permanentSchedule: "Horario", scheduleStartMonth: "Mes de inicio", scheduleHelp: "Elige los días y una hora para cada uno. Se crean eventos del día 1 al final del mes y se renuevan automáticamente.", scheduleReminder: "Recordar antes de cada tarea", remindAtStart: "Al comenzar", remind15: "15 minutos antes", remind30: "30 minutos antes", remind60: "1 hora antes", remindDay: "1 día antes", permanentTasks: "Tareas recurrentes", stopSchedule: "Detener repetición", stopScheduleConfirm: "¿Detener este horario? Se eliminarán los eventos futuros sin completar. Se conservarán los pasados y completados.", scheduleChooseDay: "Elige al menos un día y una hora para cada día seleccionado.", scheduleFrom: "Desde {month} · renovación mensual", scheduleOccurrence: "Horario recurrente" },
    ar: { makePermanent: "جعل المهمة متكررة", permanentSchedule: "الجدول", scheduleStartMonth: "شهر البداية", scheduleHelp: "اختر الأيام ووقتاً لكل يوم. تُنشأ الأحداث من أول الشهر حتى نهايته وتتجدد تلقائياً كل شهر.", scheduleReminder: "التذكير قبل كل مهمة", remindAtStart: "عند البدء", remind15: "قبل 15 دقيقة", remind30: "قبل 30 دقيقة", remind60: "قبل ساعة", remindDay: "قبل يوم", permanentTasks: "المهام المتكررة", stopSchedule: "إيقاف التكرار", stopScheduleConfirm: "إيقاف هذا الجدول؟ ستُحذف الأحداث المستقبلية غير المكتملة وتُحفظ الأحداث السابقة والمكتملة.", scheduleChooseDay: "اختر يوماً واحداً على الأقل وحدد وقتاً لكل يوم مختار.", scheduleFrom: "من {month} · يتجدد شهرياً", scheduleOccurrence: "جدول متكرر" },
    hy: { makePermanent: "Դարձնել մշտական", permanentSchedule: "Ժամանակացույց", scheduleStartMonth: "Սկսած ամսից", scheduleHelp: "Ընտրեք շաբաթվա օրերը և յուրաքանչյուրի ժամը։ Առաջադրանքները ստեղծվում են ամսվա 1-ից մինչև վերջ և ինքնաբերաբար շարունակվում։", scheduleReminder: "Հիշեցնել յուրաքանչյուր առաջադրանքից առաջ", remindAtStart: "Սկզբում", remind15: "15 րոպե առաջ", remind30: "30 րոպե առաջ", remind60: "Մեկ ժամ առաջ", remindDay: "Մեկ օր առաջ", permanentTasks: "Մշտական առաջադրանքներ", stopSchedule: "Դադարեցնել կրկնությունը", stopScheduleConfirm: "Դադարեցնե՞լ ժամանակացույցը։ Ապագա չկատարված իրադարձությունները կջնջվեն, անցածներն ու կատարվածները կպահպանվեն։", scheduleChooseDay: "Ընտրեք առնվազն մեկ օր և յուրաքանչյուր ընտրված օրվա ժամը։", scheduleFrom: "Սկսած {month} · շարունակվում է ամեն ամիս", scheduleOccurrence: "Մշտական ժամանակացույցով" }
  };
  Object.keys(scheduleTranslations).forEach(function (locale) { Object.assign(translations[locale], scheduleTranslations[locale]); });
  const priorityCalendarTranslations = {
    ru: { calendarDayTasks: "{date}: задач — {count}", urgentDay: "Есть невыполненные срочные задачи" },
    en: { calendarDayTasks: "{date}: {count} tasks", urgentDay: "Has unfinished urgent tasks" },
    zh: { calendarDayTasks: "{date}：{count}个任务", urgentDay: "有未完成的紧急任务" },
    es: { calendarDayTasks: "{date}: {count} tareas", urgentDay: "Hay tareas urgentes pendientes" },
    ar: { calendarDayTasks: "{date}: {count} مهام", urgentDay: "توجد مهام عاجلة غير مكتملة" },
    hy: { calendarDayTasks: "{date}՝ {count} առաջադրանք", urgentDay: "Կան չկատարված շտապ առաջադրանքներ" }
  };
  Object.keys(priorityCalendarTranslations).forEach(function (locale) { Object.assign(translations[locale], priorityCalendarTranslations[locale]); });
  const liquidAccents = ["blue", "purple", "pink", "red", "orange", "green", "teal", "graphite"];
  const accentTranslations = {
    ru: ["Цвет акцента", "Синий", "Фиолетовый", "Розовый", "Красный", "Оранжевый", "Зелёный", "Бирюзовый", "Графитовый"],
    en: ["Accent color", "Blue", "Purple", "Pink", "Red", "Orange", "Green", "Teal", "Graphite"],
    zh: ["主题色", "蓝色", "紫色", "粉色", "红色", "橙色", "绿色", "青色", "石墨灰"],
    es: ["Color de acento", "Azul", "Morado", "Rosa", "Rojo", "Naranja", "Verde", "Turquesa", "Grafito"],
    ar: ["لون التمييز", "أزرق", "بنفسجي", "وردي", "أحمر", "برتقالي", "أخضر", "فيروزي", "رمادي داكن"],
    hy: ["Շեշտադրման գույն", "Կապույտ", "Մանուշակագույն", "Վարդագույն", "Կարմիր", "Նարնջագույն", "Կանաչ", "Փիրուզագույն", "Գրաֆիտե"]
  };
  Object.keys(accentTranslations).forEach(function (locale) {
    translations[locale].accentColor = accentTranslations[locale][0];
    liquidAccents.forEach(function (accent, index) { translations[locale]["accent" + accent.charAt(0).toUpperCase() + accent.slice(1)] = accentTranslations[locale][index+1]; });
  });
  const extraTaskTranslations = {
    ru: { subject: "Предмет (необязательно)", noFilteredTasks: "По выбранным фильтрам заданий нет." },
    en: { subject: "Subject (optional)", noFilteredTasks: "No tasks match these filters." },
    zh: { subject: "课程（可选）", subjectPlaceholder: "例如：数学（可选）", priorityLabel: "优先级", priorityLow: "低", priorityMedium: "普通", priorityHigh: "紧急", noteLabel: "备注", notePlaceholder: "补充信息", priorityFilterAria: "按优先级筛选", filterAllPriorities: "所有优先级", noteFilterPlaceholder: "搜索备注", archive: "归档", noArchive: "归档为空。", doneOnTime: "按时完成", noFilteredTasks: "没有符合筛选条件的任务。" },
    es: { subject: "Asignatura (opcional)", subjectPlaceholder: "Por ejemplo, matemáticas (opcional)", priorityLabel: "Prioridad", priorityLow: "Baja", priorityMedium: "Normal", priorityHigh: "Urgente", noteLabel: "Nota", notePlaceholder: "Detalles adicionales", priorityFilterAria: "Filtrar por prioridad", filterAllPriorities: "Cualquier prioridad", noteFilterPlaceholder: "Buscar en notas", archive: "Archivo", noArchive: "El archivo está vacío.", doneOnTime: "Completadas a tiempo", noFilteredTasks: "Ninguna tarea coincide con estos filtros." },
    ar: { subject: "المادة (اختياري)", subjectPlaceholder: "مثال: الرياضيات (اختياري)", priorityLabel: "الأهمية", priorityLow: "منخفضة", priorityMedium: "عادية", priorityHigh: "عاجلة", noteLabel: "ملاحظة", notePlaceholder: "تفاصيل إضافية", priorityFilterAria: "تصفية حسب الأهمية", filterAllPriorities: "أي أهمية", noteFilterPlaceholder: "البحث في الملاحظات", archive: "الأرشيف", noArchive: "الأرشيف فارغ.", doneOnTime: "أُنجزت في الموعد", noFilteredTasks: "لا توجد مهام تطابق عوامل التصفية." },
    hy: { subject: "Առարկա (ըստ ցանկության)", subjectPlaceholder: "Օրինակ՝ մաթեմատիկա (ըստ ցանկության)", priorityLabel: "Կարևորություն", priorityLow: "Ցածր", priorityMedium: "Սովորական", priorityHigh: "Շտապ", noteLabel: "Նշում", notePlaceholder: "Լրացուցիչ մանրամասներ", priorityFilterAria: "Զտել ըստ կարևորության", filterAllPriorities: "Ցանկացած կարևորություն", noteFilterPlaceholder: "Որոնել նշումներում", archive: "Արխիվ", noArchive: "Արխիվը դատարկ է։", doneOnTime: "Կատարվել է ժամանակին", noFilteredTasks: "Այս զտիչներին համապատասխան առաջադրանքներ չկան։" }
  };
  Object.keys(extraTaskTranslations).forEach(function (locale) {
    Object.assign(translations[locale], extraTaskTranslations[locale]);
  });

  Object.assign(translations.en, {
    linkTelegram: "Link Telegram", signOut: "Sign out", closeDialog: "Close",
    linkInstructions: "Send /link CODE to the bot in a private chat, replacing CODE with the code below. It expires in 10 minutes.",
    copyCode: "Copy code", codeCopied: "Copied", selectCode: "Select the code manually",
    linkFailed: "Could not create a link code: {error}", sessionExpired: "Your session has expired. Sign in again."
  });
  Object.assign(translations.ru, {
    linkTelegram: "Связать Telegram", signOut: "Выйти из аккаунта", closeDialog: "Закрыть",
    linkInstructions: "Отправьте боту в личном чате /link КОД, заменив КОД на код ниже. Он действует 10 минут.",
    copyCode: "Скопировать код", codeCopied: "Скопировано", selectCode: "Выделите код вручную",
    linkFailed: "Не удалось создать код: {error}", sessionExpired: "Сессия завершена. Войдите снова."
  });

  const tg = window.Telegram && window.Telegram.WebApp;
  const initData = tg ? tg.initData : "";
  const webLink = document.getElementById("web-link");
  const webLogout = document.getElementById("web-logout");
  function configureWebActions() {
    if (!localStorage.getItem("access_token")) return;
    if (webLink && localStorage.getItem("telegram_linked") !== "true") {
      webLink.classList.remove("hidden");
      if (!webLink.dataset.bound) {
        webLink.dataset.bound = "true";
        webLink.addEventListener("click", function () {
          apiFetch("/api/auth/link-code", {method:"POST"}).then(showLinkCode).catch(function (err) { setStatus(t("linkFailed", {error: err.message})); });
        });
      }
    } else if (webLink) webLink.classList.add("hidden");
    if (webLogout) {
      webLogout.classList.remove("hidden");
      if (!webLogout.dataset.bound) {
        webLogout.dataset.bound = "true";
        webLogout.addEventListener("click", function () {
          fetch("/api/auth/logout", {method:"POST", credentials:"same-origin"}).finally(function () {
            localStorage.removeItem("access_token"); localStorage.removeItem("telegram_linked"); location.href="/";
          });
        });
      }
    }
  }
  configureWebActions();

  function showLinkCode(result) {
    const dialog = document.getElementById("link-code-dialog");
    document.getElementById("link-code-value").textContent = result.code;
    dialog.showModal();
  }

  const linkCodeDialog = document.getElementById("link-code-dialog");
  document.getElementById("copy-link-code").addEventListener("click", function () {
    const code = document.getElementById("link-code-value").textContent;
    function copied(fallbackResult) {
      this.textContent = t(fallbackResult ? "codeCopied" : "selectCode");
      if (fallbackResult) setTimeout(() => { this.textContent = t("copyCode"); }, 1800);
    }
    function fallbackCopy() {
      const field = document.createElement("textarea"); field.value = code; field.setAttribute("readonly", "");
      field.style.position = "fixed"; field.style.opacity = "0"; document.body.appendChild(field); field.select();
      const result = document.execCommand("copy"); field.remove(); copied.call(this, result);
    }
    if (!navigator.clipboard || !navigator.clipboard.writeText) { fallbackCopy.call(this); return; }
    navigator.clipboard.writeText(code).then(function () {
      this.textContent = t("codeCopied");
      setTimeout(() => { this.textContent = t("copyCode"); }, 1800);
    }.bind(this)).catch(fallbackCopy.bind(this));
  });
  document.getElementById("close-link-code").addEventListener("click", function () { linkCodeDialog.close(); });

  const listEl = document.getElementById("list");
  const emptyEl = document.getElementById("empty-state");
  const statusEl = document.getElementById("status");
  const sectionButtons = Array.from(document.querySelectorAll(".section-button"));
  const analyticsEl = document.getElementById("analytics");
  const monthProgressEl = document.getElementById("month-progress");
  const monthProgressCountEl = document.getElementById("month-progress-count");
  const analyticsLabels = {
    ru: { analyticsOnTime: "В срок за месяц", analyticsLate: "С опозданием за месяц", analyticsOpen: "Несделанные To Do (всего)", analyticsOverdue: "Просроченные To Do", monthProgress: "К прошлому месяцу", emptyMetric: "В этом списке нет заданий." },
    en: { analyticsOnTime: "On time this month", analyticsLate: "Completed late this month", analyticsOpen: "Open To Do tasks (total)", analyticsOverdue: "Overdue To Do tasks", monthProgress: "Vs. last month", emptyMetric: "No tasks in this list." },
    zh: { analyticsOnTime: "本月按时完成", analyticsLate: "本月逾期完成", analyticsOpen: "待办任务总数", analyticsOverdue: "逾期待办任务", monthProgress: "与上月相比", emptyMetric: "此列表中没有任务。" },
    es: { analyticsOnTime: "A tiempo este mes", analyticsLate: "Completadas tarde este mes", analyticsOpen: "Tareas pendientes (total)", analyticsOverdue: "Tareas pendientes vencidas", monthProgress: "Frente al mes anterior", emptyMetric: "No hay tareas en esta lista." },
    ar: { analyticsOnTime: "المنجزة في الموعد هذا الشهر", analyticsLate: "المنجزة متأخرة هذا الشهر", analyticsOpen: "مهام قائمة المهام المفتوحة (الإجمالي)", analyticsOverdue: "مهام قائمة المهام المتأخرة", monthProgress: "مقارنة بالشهر السابق", emptyMetric: "لا توجد مهام في هذه القائمة." },
    hy: { analyticsOnTime: "Այս ամիս ժամանակին կատարված", analyticsLate: "Այս ամիս ուշ կատարված", analyticsOpen: "Չկատարված To Do առաջադրանքներ (ընդամենը)", analyticsOverdue: "Ժամկետանց To Do առաջադրանքներ", monthProgress: "Նախորդ ամսվա համեմատ", emptyMetric: "Այս ցանկում առաջադրանքներ չկան։" }
  };
  Object.keys(analyticsLabels).forEach(function (locale) {
    Object.assign(translations[locale], analyticsLabels[locale]);
  });
  const calendarEl = document.getElementById("calendar");
  const calendarGridEl = document.getElementById("calendar-grid");
  const calendarMonthEl = document.getElementById("calendar-month");
  const calendarDayTitleEl = document.getElementById("calendar-day-title");
  const eventListEl = document.getElementById("event-list");
  const eventEmptyEl = document.getElementById("event-empty");
  const eventFormEl = document.getElementById("event-form");
  const eventTitleInput = document.getElementById("event-title");
  const eventPriorityInput = document.getElementById("event-priority");
  const eventDateInput = document.getElementById("event-date-time");
  const eventReminderInput = document.getElementById("event-reminder-at");
  const eventErrorEl = document.getElementById("event-error");
  const eventPermanentInput = document.getElementById("event-permanent");
  const eventPermanentToggle = document.getElementById("event-permanent-toggle");
  const eventOnceFields = document.getElementById("event-once-fields");
  const eventScheduleFields = document.getElementById("event-schedule-fields");
  const eventScheduleMonth = document.getElementById("event-schedule-month");
  const eventScheduleDays = document.getElementById("event-schedule-days");
  const eventScheduleReminder = document.getElementById("event-schedule-reminder");
  const permanentSchedulesEl = document.getElementById("permanent-schedules");
  const permanentScheduleList = document.getElementById("permanent-schedule-list");
  const weekRangeEl = document.getElementById("week-range");
  const statCompletedEl = document.getElementById("stat-completed");
  const statOnTimeEl = document.getElementById("stat-on-time");
  const statLateEl = document.getElementById("stat-late");
  const statUncompletedEl = document.getElementById("stat-uncompleted");
  const statOverdueEl = document.getElementById("stat-overdue");
  const monthPickerEl = document.getElementById("month-picker");
  const monthPickerLabelEl = document.getElementById("month-picker-label");
  const monthPrevEl = document.getElementById("month-prev");
  const monthNextEl = document.getElementById("month-next");
  const monthChartTitleEl = document.getElementById("month-chart-title");
  const weekChartEl = document.getElementById("week-chart");
  const monthChartEl = document.getElementById("month-chart");
  const analyticsDayDialogEl = document.getElementById("analytics-day-dialog");
  const analyticsDayTitleEl = document.getElementById("analytics-day-title");
  const analyticsDayListEl = document.getElementById("analytics-day-list");
  const analyticsDayEmptyEl = document.getElementById("analytics-day-empty");
  document.getElementById("analytics-day-close").addEventListener("click", function () { analyticsDayDialogEl.close(); });
  let analyticsListRequest = 0;
  analyticsEl.querySelectorAll("[data-metric]").forEach(function (button) {
    button.addEventListener("click", function () {
      if (!analyticsData) return;
      const metric = button.dataset.metric;
      const title = metric === "month" ? formatMonth(analyticsData.month) : t(button.querySelector("[data-i18n]").dataset.i18n);
      const path = "/api/analytics/items?metric=" + metric + "&month=" + encodeURIComponent(analyticsData.month);
      loadAnalyticsList(path, title);
    });
  });
  analyticsDayDialogEl.addEventListener("click", function (event) { if (event.target === analyticsDayDialogEl) analyticsDayDialogEl.close(); });

  const formEl = document.getElementById("add-form");
  const formTitleEl = document.getElementById("form-title");
  const formErrorEl = document.getElementById("form-error");
  const addToggleEl = document.getElementById("add-toggle");
  const cancelAddEl = document.getElementById("cancel-add");
  const subjectInput = document.getElementById("field-subject");
  const titleInput = document.getElementById("field-title");
  const priorityInput = document.getElementById("field-priority");
  const recurrenceInput = document.getElementById("field-recurrence");
  const recurrenceWeekdaysEl = document.getElementById("recurrence-weekdays");
  const noteInput = document.getElementById("field-note");
  const priorityFilter = document.getElementById("priority-filter");
  const noteFilter = document.getElementById("note-filter");
  const deadlineInput = document.getElementById("field-deadline");
  const deadlineDisplayEl = document.getElementById("deadline-display");
  const taskReminderDaysInput = document.getElementById("task-reminder-days");
  const taskReminderValueEl = document.getElementById("task-reminder-value");

  const settingsToggleEl = document.getElementById("settings-toggle");
  const settingsFormEl = document.getElementById("settings-form");
  const settingsErrorEl = document.getElementById("settings-error");
  const cancelSettingsEl = document.getElementById("cancel-settings");
  const themeButtons = Array.from(document.querySelectorAll(".theme-option"));
  const colorSchemeInputs = Array.from(document.querySelectorAll('input[name="color-scheme"]'));
  const systemColorScheme = window.matchMedia("(prefers-color-scheme: dark)");
  const liquidThemeStylesheet = document.getElementById("liquid-theme-stylesheet");
  const liquidAccentSetting = document.getElementById("liquid-accent-setting");
  const liquidAccentInputs = Array.from(document.querySelectorAll('.accent-option input[type="radio"]'));
  const languageSelectEl = document.getElementById("language-select");

  let editingId = null;
  let currentSection = "calendar";
  let homeworkItems = [];
  let selectedMonth = "";
  const savedLanguage = !initData && localStorage.getItem("account_language");
  let language = Object.hasOwn(translations, savedLanguage) ? savedLanguage : telegramLanguage();
  let focusKey = "";
  let focusState = { active: null, totals: {} };
  let focusInterval;
  let focusAudio;
  function enableFocusSound() {
    try {
      const Audio = window.AudioContext || window.webkitAudioContext;
      if (!Audio) return;
      if (!focusAudio) focusAudio = new Audio();
      if (focusAudio.state !== "running") focusAudio.resume().catch(() => {});
    } catch { /* Audio may be unavailable in the webview. */ }
  }
  function playFocusSound() {
    if (!focusAudio || focusAudio.state !== "running") return;
    const now = focusAudio.currentTime;
    [660, 880].forEach((frequency, index) => {
      const start = now + index * 0.24;
      const tone = focusAudio.createOscillator();
      const gain = focusAudio.createGain();
      tone.frequency.value = frequency;
      gain.gain.setValueAtTime(0, start);
      gain.gain.linearRampToValueAtTime(0.18, start + 0.02);
      gain.gain.exponentialRampToValueAtTime(0.001, start + 0.23);
      tone.connect(gain);
      gain.connect(focusAudio.destination);
      tone.onended = () => { tone.disconnect(); gain.disconnect(); };
      tone.start(start);
      tone.stop(start + 0.24);
    });
  }
  document.addEventListener("click", () => {
    if (focusState.active && focusAudio?.state !== "running") enableFocusSound();
  }, true);
  const focusLabels = {
    ru: ["Фокус", "Финиш", "Время фокуса", "мин"],
    en: ["Focus", "Finish", "Focus time", "min"],
    es: ["Enfoque", "Finalizar", "Tiempo de enfoque", "min"],
    zh: ["专注", "结束", "专注时间", "分钟"],
    ar: ["تركيز", "إنهاء", "وقت التركيز", "دقيقة"],
    hy: ["Կենտրոնացում", "Ավարտել", "Կենտրոնացման ժամանակ", "րոպե"]
  };
  const minute = 60000;
  function durationOf(active) { return active.duration || 25 * minute; }
  function focusClock(remaining) {
    return remaining <= 0 ? "−" + focusTime(-remaining) : focusTime(remaining + 999);
  }
  function showFocusInput(input, running, clock) {
    if (running) {
      if (!input.readOnly) input.dataset.minutes = input.value;
      input.type = "text";
      input.readOnly = true;
      input.value = clock;
    } else if (input.readOnly) {
      input.type = "number";
      input.readOnly = false;
      input.value = input.dataset.minutes;
    }
    input.classList.toggle("focus-overtime", !!running && clock.startsWith("−"));
  }
  function updateFocusBadges(active, clock) {
    document.querySelectorAll("[data-focus-input]").forEach(input => {
      showFocusInput(input, active && active.key === input.dataset.focusInput, clock);
    });
    document.querySelectorAll("[data-focus-keys]").forEach(badge => {
      const visible = active && badge.dataset.focusKeys.split(" ").includes(active.key);
      badge.textContent = visible ? clock : "";
    });
  }
  function focusTime(ms) {
    const seconds = Math.floor(ms / 1000);
    return Math.floor(seconds / 60) + ":" + String(seconds % 60).padStart(2, "0");
  }
  function readFocus() {
    return JSON.parse(localStorage.getItem(focusKey) || '{"active":null,"totals":{}}');
  }
  function paintFocus() {
    clearInterval(focusInterval);
    const labels = focusLabels[language] || focusLabels.en;
    const active = focusState.active;
    document.getElementById("focus-panel").classList.toggle("hidden", !active);
    if (active) {
      document.getElementById("focus-title").textContent = active.title;
      document.getElementById("focus-stop").textContent = labels[1];
      document.getElementById("focus-less").textContent = "−1 " + labels[3];
      document.getElementById("focus-more").textContent = "+1 " + labels[3];
      function tick() {
        const remaining = Math.min(durationOf(active), active.start + durationOf(active) - Date.now());
        const clock = focusClock(remaining);
        document.getElementById("focus-clock").textContent = clock;
        document.getElementById("focus-less").disabled = remaining <= minute;
        document.getElementById("focus-more").disabled = remaining <= 0 || durationOf(active) >= 180 * minute;
        updateFocusBadges(active, clock);
        if (remaining <= 0 && !active.expired) changeFocus(null, active.start, 0, true);
      }
      focusInterval = setInterval(tick, 1000);
      tick();
    } else updateFocusBadges(null, "");
    document.querySelectorAll("[data-focus-start]").forEach(button => {
      const running = active && active.key === button.dataset.focusStart;
      button.disabled = !!active && !running;
      button.textContent = running ? labels[1] : labels[0];
    });
    document.querySelectorAll("[data-focus-total]").forEach(label => {
      const total = focusState.totals[label.dataset.focusTotal];
      label.textContent = total ? labels[2] + " · " + focusTime(total) : "";
    });
  }
  async function changeFocus(next, expectedStart, delta = 0, expiredOnly = false) {
    function update() {
      const state = readFocus();
      const active = state.active;
      let ring = false;
      if (next && !active) state.active = next;
      if (!next && active && active.start === expectedStart) {
        const duration = durationOf(active);
        const elapsed = Math.max(0, Date.now() - active.start);
        if (expiredOnly) {
          if (elapsed >= duration && !active.expired) {
            active.expired = true;
            ring = true;
          }
        } else if (delta) {
          const adjusted = duration + delta * minute;
          if (elapsed < duration && adjusted > elapsed && adjusted <= 180 * minute) active.duration = adjusted;
        } else {
          state.totals[active.key] = (state.totals[active.key] || 0) + elapsed;
          state.active = null;
        }
      }
      localStorage.setItem(focusKey, JSON.stringify(state));
      focusState = state;
      paintFocus();
      if (ring) playFocusSound();
    }
    try {
      if (navigator.locks) await navigator.locks.request(focusKey, update);
      else update();
    } catch (error) { setStatus(error.message); }
  }
  document.getElementById("focus-stop").onclick = () => {
    if (focusState.active) changeFocus(null, focusState.active.start);
  };
  for (const [id, delta] of [["focus-less", -1], ["focus-more", 1]]) {
    document.getElementById(id).onclick = () => {
      if (focusState.active) changeFocus(null, focusState.active.start, delta);
    };
  }
  window.addEventListener("storage", event => {
    if (focusKey && event.key === focusKey) { focusState = readFocus(); paintFocus(); }
  });
  function appendFocus(body, kind, item) {
    if (!focusKey) return;
    const key = kind + "-" + item.id;
    const labels = focusLabels[language] || focusLabels.en;
    const total = document.createElement("small");
    total.dataset.focusTotal = key;
    if (focusState.totals[key]) total.textContent = labels[2] + " · " + focusTime(focusState.totals[key]);
    body.appendChild(total);
    if (item.completed) return;
    const button = document.createElement("button");
    button.type = "button";
    button.dataset.focusStart = key;
    button.className = "button secondary";
    const active = focusState.active;
    const running = active && active.key === key;
    button.textContent = running ? labels[1] : labels[0];
    button.disabled = !!active && !running;
    const minutes = document.createElement("input");
    minutes.type = "number";
    minutes.min = "1";
    minutes.max = "180";
    minutes.required = true;
    minutes.value = "25";
    minutes.dir = "ltr";
    minutes.dataset.focusInput = key;
    if (running) {
      minutes.value = String(durationOf(active) / minute);
      showFocusInput(minutes, true, focusClock(active.start + durationOf(active) - Date.now()));
    }
    minutes.setAttribute("aria-label", labels[0] + " (" + labels[3] + ")");
    const controls = document.createElement("label");
    controls.className = "focus-duration";
    const unit = document.createElement("span");
    unit.textContent = labels[3];
    controls.append(minutes, unit);
    button.onclick = () => {
      if (focusState.active?.key === key) {
        changeFocus(null, focusState.active.start);
        return;
      }
      if (!minutes.reportValidity()) return;
      enableFocusSound();
      changeFocus({ key, title: item.title, start: Date.now(), duration: minutes.valueAsNumber * minute });
    };
    body.append(controls, button);
  }
  function focusBadge(keys) {
    const badge = document.createElement("small");
    badge.dataset.focusKeys = keys;
    badge.dir = "ltr";
    badge.setAttribute("role", "timer");
    const active = focusState.active;
    if (active && keys.split(" ").includes(active.key)) {
      badge.textContent = focusClock(active.start + durationOf(active) - Date.now());
    }
    return badge;
  }
  let settingsOriginalLanguage = language;
  let designTheme = "liquid";
  let settingsOriginalTheme = "liquid";
  let liquidAccent = "blue";
  let settingsOriginalAccent = "blue";
  let colorScheme = "system";
  let settingsOriginalColorScheme = "system";
  let appearanceTouched = false;
  let languageTouched = false;
  let analyticsData = null;
  let calendarMonth = new Date().getFullYear() + "-" + String(new Date().getMonth() + 1).padStart(2, "0");
  let selectedCalendarDate = new Date().getFullYear() + "-" + String(new Date().getMonth() + 1).padStart(2, "0") + "-" + String(new Date().getDate()).padStart(2, "0");
  let calendarEvents = [];
  let eventSchedules = [];
  let editingEventId = null;
  let eventReminderCustomized = false;

  applyDesignTheme();
  systemColorScheme.addEventListener("change", function () {
    if (colorScheme === "system") applyColorScheme();
  });
  colorSchemeInputs.forEach(function (input) {
    input.addEventListener("change", function () {
      if (!input.checked) return;
      colorScheme = input.value;
      appearanceTouched = true;
      applyColorScheme();
    });
  });

  if (tg) {
    tg.ready();
    tg.expand();
  }

  fetch("/api/auth/refresh", {method:"POST", credentials:"same-origin"}).then(function (response) {
    if (!response.ok) throw new Error("no web session");
    return response.json();
  }).then(function (tokens) {
    localStorage.setItem("access_token", tokens.access_token);
    localStorage.setItem("telegram_linked", String(tokens.telegram_linked));
    configureWebActions();
    loadHomework();
  }).catch(function () {
    if (localStorage.getItem("access_token")) {
      configureWebActions();
      loadHomework();
      return;
    }
    if (initData) {
      loadHomework();
      return;
    }
    setStatus(t("openTelegram"));
  });

  sectionButtons.forEach(function (button) {
    button.addEventListener("click", function () {
      currentSection = button.dataset.section;
      sectionButtons.forEach(function (item) { item.classList.toggle("active", item === button); });
      if (currentSection !== "calendar") { eventFormEl.classList.add("hidden"); formEl.classList.add("hidden"); settingsFormEl.classList.add("hidden"); }
      renderCurrentSection();
      if (currentSection === "analytics") loadAnalytics();
    });
  });

  monthPickerEl.addEventListener("change", function () {
    if (!monthPickerEl.value) return;
    selectedMonth = monthPickerEl.value;
    updateMonthPickerLabel();
    loadAnalytics();
  });
  monthPrevEl.addEventListener("click", function () { shiftSelectedMonth(-1); });
  monthNextEl.addEventListener("click", function () { shiftSelectedMonth(1); });
  document.getElementById("calendar-prev").addEventListener("click", function () { shiftCalendarMonth(-1); });
  document.getElementById("calendar-next").addEventListener("click", function () { shiftCalendarMonth(1); });
  document.getElementById("calendar-add-event").addEventListener("click", openEventForm);
  document.getElementById("cancel-event").addEventListener("click", function () { eventFormEl.classList.add("hidden"); });
  eventFormEl.addEventListener("submit", submitEvent);
  eventPermanentInput.addEventListener("change", updateEventScheduleMode);
  eventDateInput.addEventListener("input", updateDefaultEventReminder);
  eventDateInput.addEventListener("change", updateDefaultEventReminder);
  eventReminderInput.addEventListener("input", function () { eventReminderCustomized = true; });
  eventReminderInput.addEventListener("change", function () { eventReminderCustomized = true; });
  languageSelectEl.addEventListener("change", function () {
    languageTouched = true;
    language = languageSelectEl.value;
    applyLanguage();
  });
  themeButtons.forEach(function (button) {
    button.addEventListener("click", function () {
      designTheme = button.dataset.theme;
      appearanceTouched = true;
      applyDesignTheme();
    });
  });
  liquidAccentInputs.forEach(function (input) {
    input.addEventListener("change", function () {
      if (!input.checked) return;
      liquidAccent = input.value;
      appearanceTouched = true;
      applyDesignTheme();
    });
  });
  taskReminderDaysInput.addEventListener("input", updateTaskReminderDisplay);
  deadlineInput.addEventListener("change", updateDeadlineDisplay);
  priorityFilter.addEventListener("change", renderCurrentSection);
  noteFilter.addEventListener("input", renderCurrentSection);
  recurrenceInput.addEventListener("change", function () {
    recurrenceWeekdaysEl.classList.toggle("hidden", recurrenceInput.value !== "weekly");
    if (recurrenceInput.value === "weekly" && !recurrenceWeekdaysEl.querySelector("input:checked") && deadlineInput.value) {
      const day = new Date(deadlineInput.value + "T00:00:00").getDay();
      recurrenceWeekdaysEl.querySelector('input[value="' + (day === 0 ? 7 : day) + '"]').checked = true;
    }
  });

  addToggleEl.addEventListener("click", function () {
    if (currentSection !== "calendar") {
      currentSection = "calendar";
      sectionButtons.forEach(function (button) { button.classList.toggle("active", button.dataset.section === "calendar"); });
      renderCurrentSection();
    }
    openEventForm();
  });

  cancelAddEl.addEventListener("click", function () {
    closeAddForm();
  });

  formEl.addEventListener("submit", function (event) {
    event.preventDefault();
    hideFormError();

    const payload = {
      subject: subjectInput.value.trim(),
      title: titleInput.value.trim(),
      priority: priorityInput.value,
      note: noteInput.value.trim(),
      deadline: deadlineInput.value,
      reminder_days: [Number(taskReminderDaysInput.value)],
      recurrence: recurrenceInput.value,
      recurrence_days: Array.from(recurrenceWeekdaysEl.querySelectorAll('input:checked')).map(function (input) { return Number(input.value); }),
    };
    if (!payload.title || !payload.deadline || !payload.reminder_days.length) {
      showFormError(t("fillAll"));
      return;
    }
    if (payload.recurrence === "weekly" && payload.recurrence_days.length === 0) { showFormError(t("recurrenceChooseDay")); return; }

    if (editingId) {
      updateHomework(editingId, payload);
    } else {
      createHomework(payload);
    }
  });

  settingsToggleEl.addEventListener("click", function () {
    const wasHidden = settingsFormEl.classList.contains("hidden");
    formEl.classList.add("hidden");
    if (wasHidden) {
      openSettingsForm();
    } else {
      settingsFormEl.classList.add("hidden");
    }
  });

  cancelSettingsEl.addEventListener("click", function () {
    hideSettingsError();
    language = settingsOriginalLanguage;
    designTheme = settingsOriginalTheme;
    liquidAccent = settingsOriginalAccent;
    colorScheme = settingsOriginalColorScheme;
    applyDesignTheme();
    languageTouched = false;
    applyLanguage();
    settingsFormEl.classList.add("hidden");
  });

  settingsFormEl.addEventListener("submit", function (event) {
    event.preventDefault();
    hideSettingsError();
    saveSettings(language, designTheme, liquidAccent, colorScheme);
  });

  function openAddForm() {
    editingId = null;
    formEl.reset();
    updateDeadlineDisplay();
    setTaskReminderDays(7);
    recurrenceWeekdaysEl.querySelectorAll('input[type="checkbox"]').forEach(function (input) { input.checked = false; });
    recurrenceWeekdaysEl.classList.add("hidden");
    hideFormError();
    formTitleEl.textContent = t("newTask");
    formEl.querySelector('button[type="submit"]').textContent = t("save");
    formEl.classList.remove("hidden");
    subjectInput.focus();
  }

  function openEditForm(item) {
    eventFormEl.classList.add("hidden");
    editingId = item.id;
    hideFormError();
    subjectInput.value = item.subject;
    titleInput.value = item.title;
    priorityInput.value = item.priority || "medium";
    recurrenceInput.value = item.recurrence || "";
    recurrenceWeekdaysEl.querySelectorAll('input[type="checkbox"]').forEach(function (input) { input.checked = (item.recurrence_days || []).includes(Number(input.value)); });
    recurrenceWeekdaysEl.classList.toggle("hidden", recurrenceInput.value !== "weekly");
    noteInput.value = item.note || "";
    deadlineInput.value = item.deadline;
    updateDeadlineDisplay();
    setTaskReminderDays(item.reminder_days && item.reminder_days.length ? item.reminder_days[0] : 7);
    formTitleEl.textContent = t("editTask", { id: item.id });
    formEl.querySelector('button[type="submit"]').textContent = t("saveChanges");
    settingsFormEl.classList.add("hidden");
    formEl.classList.remove("hidden");
    subjectInput.focus();
  }

  function closeAddForm() {
    editingId = null;
    formEl.reset();
    updateDeadlineDisplay();
    setTaskReminderDays(7);
    recurrenceInput.value = "";
    recurrenceWeekdaysEl.querySelectorAll('input[type="checkbox"]').forEach(function (input) { input.checked = false; });
    recurrenceWeekdaysEl.classList.add("hidden");
    hideFormError();
    formEl.classList.add("hidden");
  }

  function setTaskReminderDays(days) {
    taskReminderDaysInput.value = String(Math.min(20, Math.max(1, days)));
    updateTaskReminderDisplay();
  }

  function updateDeadlineDisplay() {
    const placeholders = {
      ru: "ДД.ММ.ГГГГ", en: "MM/DD/YYYY", zh: "YYYY/MM/DD", es: "DD/MM/AAAA",
      ar: "\u064a\u0648\u0645/\u0634\u0647\u0631/\u0633\u0646\u0629", hy: "\u0555\u0555.\u0531\u0531.\u054f\u054f\u054f\u054f"
    };
    deadlineDisplayEl.textContent = deadlineInput.value ? formatDate(deadlineInput.value) : placeholders[language] || placeholders.ru;
  }

  function updateTaskReminderDisplay() {
    const days = Number(taskReminderDaysInput.value);
    taskReminderValueEl.textContent = days + " " + dayUnit(days);
    taskReminderValueEl.value = taskReminderValueEl.textContent;
    taskReminderDaysInput.style.setProperty("--reminder-progress", ((days - 1) / 19 * 100) + "%");
    formEl.dataset.reminderZone = days <= 5 ? "pink" : days <= 14 ? "orange" : "blue";
  }

  function openSettingsForm() {
    hideSettingsError();
    languageTouched = false;
    settingsOriginalLanguage = language;
    settingsOriginalTheme = designTheme;
    settingsOriginalAccent = liquidAccent;
    settingsOriginalColorScheme = colorScheme;
    appearanceTouched = false;
    settingsFormEl.classList.remove("hidden");
    apiFetch("/api/settings")
      .then(function (settings) {
        settingsOriginalTheme = (settings && settings.design_theme) || "liquid";
        settingsOriginalAccent = (settings && settings.liquid_accent) || "blue";
        settingsOriginalColorScheme = (settings && settings.color_scheme) || "system";
        if (!appearanceTouched) {
          designTheme = settingsOriginalTheme;
          liquidAccent = settingsOriginalAccent;
          colorScheme = settingsOriginalColorScheme;
        }
        applyDesignTheme();
        if (!languageTouched) {
          settingsOriginalLanguage = (settings && settings.language) || language;
          language = settingsOriginalLanguage;
          applyLanguage();
        }
      })
      .catch(function () {
        applyDesignTheme();
        settingsOriginalLanguage = language;
      });
  }

  function saveSettings(selectedLanguage, selectedTheme, selectedAccent, selectedColorScheme) {
    const submitButton = settingsFormEl.querySelector('button[type="submit"]');
    submitButton.disabled = true;
    apiFetch("/api/settings", { method: "PUT", body: JSON.stringify({ language: selectedLanguage, design_theme: selectedTheme, liquid_accent: selectedAccent, color_scheme: selectedColorScheme }) })
      .then(function () {
        haptic("notificationSuccess");
        settingsOriginalLanguage = selectedLanguage;
        localStorage.setItem("account_language", selectedLanguage);
        settingsOriginalTheme = selectedTheme;
        settingsOriginalAccent = selectedAccent;
        settingsOriginalColorScheme = selectedColorScheme;
        languageTouched = false;
        settingsFormEl.classList.add("hidden");
      })
      .catch(function (err) {
        showSettingsError(err.message);
      })
      .finally(function () {
        submitButton.disabled = false;
      });
  }

  function applyDesignTheme() {
    if (designTheme !== "classic" && designTheme !== "liquid") designTheme = "liquid";
    if (!liquidAccents.includes(liquidAccent)) liquidAccent = "blue";
    liquidThemeStylesheet.disabled = designTheme !== "liquid";
    document.body.dataset.theme = designTheme;
    document.body.dataset.accent = liquidAccent;
    applyColorScheme();
    liquidAccentSetting.classList.toggle("hidden", designTheme !== "liquid");
    liquidAccentSetting.disabled = designTheme !== "liquid";
    liquidAccentInputs.forEach(function (input) { input.checked = input.value === liquidAccent; });
    themeButtons.forEach(function (button) {
      const selected = button.dataset.theme === designTheme;
      button.classList.toggle("active", selected);
      button.setAttribute("aria-pressed", selected ? "true" : "false");
    });
  }

  function applyColorScheme() {
    if (!["system", "light", "dark"].includes(colorScheme)) colorScheme = "system";
    const resolved = colorScheme === "system" ? (systemColorScheme.matches ? "dark" : "light") : colorScheme;
    document.body.dataset.colorScheme = resolved;
    document.documentElement.style.colorScheme = resolved;
    colorSchemeInputs.forEach(function (input) { input.checked = input.value === colorScheme; });
  }

  var calendarOrders = {};
  function loadHomework() {
    setStatus(t("loading"));
    return Promise.all([apiFetch("/api/homework"), fetchAnalytics(), apiFetch("/api/settings"), fetchCalendarEvents(), apiFetch("/api/event-schedules"), apiFetch("/api/calendar-order")])
      .then(function (results) {
        calendarOrders = results[5];
        homeworkItems = results[0] || [];
        language = results[2].language || telegramLanguage();
        localStorage.setItem("account_language", language);
        focusKey = "todo-focus:" + results[2].account_id;
        focusState = readFocus();
        designTheme = results[2].design_theme || "liquid";
        settingsOriginalTheme = designTheme;
        liquidAccent = results[2].liquid_accent || "blue";
        colorScheme = results[2].color_scheme || "system";
        settingsOriginalColorScheme = colorScheme;
        settingsOriginalAccent = liquidAccent;
        applyDesignTheme();
        settingsOriginalLanguage = language;
        languageTouched = false;
        applyLanguage();
        renderCurrentSection();
        renderAnalytics(results[1] || {});
        calendarEvents = results[3] || [];
        eventSchedules = results[4] || [];
        renderCalendar();
        setStatus("");
      })
      .catch(function (err) {
        setStatus(t("loadTasksError") + err.message);
      });
  }

  function createHomework(payload) {
    const submitButton = formEl.querySelector('button[type="submit"]');
    submitButton.disabled = true;
    apiFetch("/api/homework", { method: "POST", body: JSON.stringify(payload) })
      .then(function () {
        closeAddForm();
        haptic("notificationSuccess");
        loadHomework();
      })
      .catch(function (err) {
        showFormError(err.message);
      })
      .finally(function () {
        submitButton.disabled = false;
      });
  }

  function updateHomework(id, payload) {
    const submitButton = formEl.querySelector('button[type="submit"]');
    submitButton.disabled = true;
    apiFetch("/api/homework/" + id, { method: "PUT", body: JSON.stringify(payload) })
      .then(function () {
        closeAddForm();
        haptic("notificationSuccess");
        loadHomework();
      })
      .catch(function (err) {
        showFormError(err.message);
      })
      .finally(function () {
        submitButton.disabled = false;
      });
  }

  function deleteHomework(id, itemEl) {
    askForConfirmation(t("deleteConfirm")).then(function (ok) {
      if (!ok) return;
      apiFetch("/api/homework/" + id, { method: "DELETE" })
        .then(function () {
          haptic("notificationSuccess");
          loadHomework();
        })
        .catch(function (err) {
          setStatus(t("deleteError") + err.message);
        });
    });
  }

  function renderList(items) {
    listEl.innerHTML = "";
    if (!items.length) {
      emptyEl.textContent = emptyMessage();
      emptyEl.classList.remove("hidden");
      return;
    }
    emptyEl.classList.add("hidden");

    items.forEach(function (item) {
      listEl.appendChild(renderItem(item));
    });
  }

  function enableTaskReordering(li, item) {
    if (item.completed) return;
    let pressTimer = null;
    let dragging = false;
    let pointerId = null;
    let startY = 0;
    let targetId = item.id;
    li.addEventListener("pointerdown", function (event) {
      if (!event.isPrimary || event.button !== 0 || event.target.closest("button,input,label,select,a")) return;
      pointerId = event.pointerId;
      startY = event.clientY;
      targetId = item.id;
      if (event.pointerType === "mouse") event.preventDefault();
      li.setPointerCapture(pointerId);
      pressTimer = window.setTimeout(function () {
        dragging = true;
        li.classList.add("is-dragging");
        if (navigator.vibrate) navigator.vibrate(25);
      }, event.pointerType === "mouse" ? 0 : 400);
    });
    li.addEventListener("pointermove", function (event) {
      if (event.pointerId !== pointerId) return;
      if (!dragging && Math.abs(event.clientY - startY) > 10) {
        window.clearTimeout(pressTimer);
        pressTimer = null;
      }
      if (!dragging) return;
      event.preventDefault();
      const underPointer = document.elementFromPoint(event.clientX, event.clientY);
      const other = underPointer && underPointer.closest("#list .item");
      if (other && other !== li && !other.classList.contains("is-done")) {
        targetId = Number(other.dataset.taskId);
        const rect = other.getBoundingClientRect();
        other.parentNode.insertBefore(li, event.clientY < rect.top + rect.height / 2 ? other : other.nextSibling);
        li.setPointerCapture(pointerId);
      }
    });
    function finishDrag(event) {
      if (event.pointerId !== pointerId) return;
      window.clearTimeout(pressTimer);
      pressTimer = null;
      pointerId = null;
      if (!dragging) return;
      dragging = false;
      li.classList.remove("is-dragging");
      const openItems = homeworkItems.filter(function (task) { return !task.completed; });
      const from = openItems.findIndex(function (task) { return task.id === item.id; });
      const to = openItems.findIndex(function (task) { return task.id === targetId; });
      const direction = to < from ? -1 : 1;
      let remaining = Math.abs(to - from);
      let move = Promise.resolve();
      while (remaining-- > 0) {
        move = move.then(function () {
          return apiFetch("/api/homework/" + item.id + "/move", { method: "PUT", body: JSON.stringify({ direction: direction }) });
        });
      }
      move.then(loadHomework).catch(function (err) { setStatus(t("statusError") + err.message); loadHomework(); });
    }
    li.addEventListener("pointerup", finishDrag);
    li.addEventListener("pointercancel", finishDrag);
  }

  function renderCurrentSection() {
    const analyticsMode = currentSection === "analytics";
    const calendarMode = currentSection === "calendar";
    addToggleEl.setAttribute("aria-label", t("addEvent"));
    analyticsEl.classList.toggle("hidden", !analyticsMode);
    calendarEl.classList.toggle("hidden", !calendarMode);
    listEl.classList.toggle("hidden", analyticsMode || calendarMode);
    document.getElementById("task-filters").classList.toggle("hidden", analyticsMode || calendarMode);
    if (analyticsMode) {
      emptyEl.classList.add("hidden");
      return;
    }
    if (calendarMode) { emptyEl.classList.add("hidden"); renderCalendar(); return; }
    const items = homeworkItems.filter(function (item) {
      if (currentSection === "completed" && !item.completed) return false;
      if (currentSection === "overdue" && (item.completed || item.days_left >= 0)) return false;
      if (currentSection === "uncompleted" && item.completed) return false;
      if (priorityFilter.value !== "all" && item.priority !== priorityFilter.value) return false;
      return !noteFilter.value.trim() || (item.note || "").toLocaleLowerCase().includes(noteFilter.value.trim().toLocaleLowerCase());
    });
    renderList(items);
  }

  function shiftCalendarMonth(amount) {
    const p = calendarMonth.split("-");
    const d = new Date(Number(p[0]), Number(p[1]) - 1 + amount, 1);
    calendarMonth = d.getFullYear() + "-" + String(d.getMonth() + 1).padStart(2, "0");
    selectedCalendarDate = calendarMonth + "-01";
    fetchCalendarEvents().then(function (events) { calendarEvents = events || []; renderCalendar(); })
      .catch(function (err) { setStatus(t("eventError") + err.message); });
  }

  async function refreshCalendar() {
    if (document.hidden || currentSection !== "calendar" || calendarPress) return;
    const month = calendarMonth;
    try {
      const [tasks, events, orders] = await Promise.all([apiFetch("/api/homework"), fetchCalendarEvents(), apiFetch("/api/calendar-order")]);
      if (month !== calendarMonth || currentSection !== "calendar" || calendarPress) return;
      if (JSON.stringify([tasks, events, orders]) === JSON.stringify([homeworkItems, calendarEvents, calendarOrders])) return;
      homeworkItems = tasks || [];
      calendarEvents = events || [];
      calendarOrders = orders;
      renderCalendar();
    } catch (err) { setStatus(t("loadTasksError") + err.message); }
  }
  document.addEventListener("visibilitychange", refreshCalendar);
  setInterval(refreshCalendar, 15000);

  function fetchCalendarEvents() { return apiFetch("/api/events?month=" + encodeURIComponent(calendarMonth)); }

  function taskPriority(item) { return item.priority || "medium"; }
  function matchesCalendarPriority(item) { return priorityFilter.value === "all" || taskPriority(item) === priorityFilter.value; }
  function priorityBadge(item) {
    const value = taskPriority(item);
    const badge = document.createElement("p"); badge.className = "item-priority priority-" + value;
    badge.textContent = (value === "high" ? "! " : "") + t("priority" + value.charAt(0).toUpperCase() + value.slice(1));
    return badge;
  }

  function renderCalendar(dragSource) {
    renderPermanentSchedules();
    const visibleEvents = calendarEvents.filter(matchesCalendarPriority);
    const visibleTasks = homeworkItems.filter(matchesCalendarPriority);
    const dayCompletion = new Map();
    function countTask(date, item) {
      dayCompletion.set(date, item.completed && dayCompletion.get(date) !== "pending" ? "complete" : "pending");
    }
    calendarEvents.forEach(item => countTask(eventDateKey(item), item));
    homeworkItems.forEach(item => countTask(item.deadline, item));
    const p = calendarMonth.split("-");
    const year = Number(p[0]), month = Number(p[1]) - 1;
    calendarMonthEl.textContent = new Date(year, month, 1).toLocaleDateString(languageLocale(), { month: "long", year: "numeric" });
    calendarGridEl.replaceChildren();
    const weekdayNames = [];
    for (let i = 0; i < 7; i++) weekdayNames.push(new Date(2024, 0, 1 + i).toLocaleDateString(languageLocale(), { weekday: "short" }));
    weekdayNames.forEach(function (name) { const label = document.createElement("span"); label.className = "calendar-weekday"; label.textContent = name; calendarGridEl.appendChild(label); });
    const firstOffset = (new Date(year, month, 1).getDay() + 6) % 7;
    const days = new Date(year, month + 1, 0).getDate();
    for (let blank = 0; blank < firstOffset; blank++) { const spacer = document.createElement("span"); spacer.className = "calendar-blank"; calendarGridEl.appendChild(spacer); }
    for (let day = 1; day <= days; day++) {
      const key = calendarMonth + "-" + String(day).padStart(2, "0");
      const button = document.createElement("button");
      const entries = visibleEvents.filter(function (item) { return eventDateKey(item) === key; }).concat(visibleTasks.filter(function (item) { return item.deadline === key; }));
      const important = entries.some(function (item) { return taskPriority(item) === "high" && !item.completed; });
      button.type = "button"; button.className = "calendar-date" + (key === selectedCalendarDate ? " selected" : "");
      button.setAttribute("aria-pressed", String(key === selectedCalendarDate));
      button.dataset.dropDate = key;
      if (dayCompletion.has(key)) button.dataset.completion = dayCompletion.get(key);
      button.setAttribute("aria-label", t("calendarDayTasks", {date:formatDate(key),count:entries.length}) + (important ? ". " + t("urgentDay") : ""));
      button.textContent = String(day);
      if (entries.length) {
        const dots = document.createElement("span");
        dots.className = "calendar-dots";
        dots.setAttribute("aria-hidden", "true");
        for (const item of entries) {
          const dot = document.createElement("i");
          dot.className = taskPriority(item) === "high" ? "calendar-dot urgent" : "calendar-dot";
          dots.appendChild(dot);
        }
        button.appendChild(dots);
      }
      button.addEventListener("click", function () { selectedCalendarDate = key; renderCalendar(); });
      if (entries.length) button.appendChild(focusBadge(entries.map(item => (item.event_at ? "event-" : "homework-") + item.id).join(" ")));
      calendarGridEl.appendChild(button);
    }
    calendarDayTitleEl.textContent = formatDate(selectedCalendarDate);
    const dayItems = visibleEvents.filter(function (item) { return eventDateKey(item) === selectedCalendarDate; });
    const dayTasks = visibleTasks.filter(function (item) { return item.deadline === selectedCalendarDate; });
    for (const child of Array.from(eventListEl.children)) {
      if (child !== dragSource) child.remove();
    }
    eventEmptyEl.textContent = t(priorityFilter.value === "all" ? "noEvents" : "noFilteredTasks");
    eventEmptyEl.classList.toggle("hidden", dayItems.length + dayTasks.length > 0);
    const orderKey = focusKey + ":calendar-order:" + selectedCalendarDate;
    const savedOrder = calendarOrders?.[selectedCalendarDate] || JSON.parse(localStorage.getItem(orderKey) || "[]");
    const rows = dayItems.map(item => ({ item, legacy: false })).concat(dayTasks.map(item => ({ item, legacy: true })));
    const ranks = new Map(savedOrder.map((id, index) => [id, index]));
    for (const row of rows) row.key = (row.legacy ? "homework-" : "event-") + row.item.id;
    rows.sort((a, b) => (ranks.get(a.key) ?? rows.length + ranks.size) - (ranks.get(b.key) ?? rows.length + ranks.size));
    for (const { item, legacy, key } of rows) {
      if (key === dragSource?.dataset?.calendarTask) continue;
      const li = legacy ? renderItem(item) : renderCalendarEvent(item);
      li.dataset.calendarTask = key;
      if (!item.completed) enableCalendarDrag(li, item, legacy);
      eventListEl.appendChild(li);
    }
  }

  let calendarPress = false;
  function enableCalendarDrag(li, item, legacy) {
    li.addEventListener("pointerdown", down => {
      if (down.pointerType !== "touch" && down.isPrimary && down.button === 0) begin(down, down, false);
    });
    li.addEventListener("touchstart", down => {
      if (down.touches.length === 1) begin(down, down.changedTouches[0], true);
    }, { passive: true });
    function begin(down, point, touch) {
      if (calendarPress || down.target.closest("button,input,label,select,a")) return;
      calendarPress = true;
      const sourceDate = selectedCalendarDate;
      const slot = document.createElement("li");
      slot.className = "calendar-drag-slot";
      slot.dataset.calendarTask = li.dataset.calendarTask;
      slot.setAttribute("aria-hidden", "true");
      const listeners = new AbortController();
      const options = { signal: listeners.signal };
      let ghost, targetDay, hoverSince, frame, lastFrame, offsetX, offsetY;
      let x = point.clientX, y = point.clientY;
      const mouse = !touch && down.pointerType === "mouse";
      if (mouse) down.preventDefault();
      function startDrag() {
        const rect = li.getBoundingClientRect();
        offsetX = point.clientX - rect.left;
        offsetY = point.clientY - rect.top;
        ghost = li.cloneNode(true);
        ghost.inert = true;
        ghost.setAttribute("aria-hidden", "true");
        ghost.classList.add("calendar-drag-preview");
        ghost.style.width = rect.width + "px";
        ghost.style.transform = "translate3d(" + rect.left + "px," + rect.top + "px,0)";
        document.body.appendChild(ghost);
        slot.style.height = rect.height + "px";
        li.before(slot);
        li.classList.add("calendar-drag-source");
        window.getSelection()?.removeAllRanges();
        frame = requestAnimationFrame(track);
      }
      const hold = mouse ? null : setTimeout(startDrag, 400);
      function openDay(day) {
        selectedCalendarDate = day;
        renderCalendar(li);
        eventEmptyEl.classList.add("hidden");
        eventListEl.appendChild(slot);
      }
      function locate(time) {
        const hit = document.elementFromPoint(x, y);
        const day = hit?.closest("[data-drop-date]");
        if (targetDay !== day) {
          targetDay?.classList.remove("calendar-drop-target");
          hoverSince = time;
        }
        targetDay = day;
        targetDay?.classList.add("calendar-drop-target");
        if (day && day.dataset.dropDate !== selectedCalendarDate && time - hoverSince >= 350) {
          openDay(day.dataset.dropDate);
          return hit;
        }
        const row = hit?.closest("[data-calendar-task]");
        if (row && row !== slot && row !== li && row.parentNode === eventListEl) {
          const rect = row.getBoundingClientRect();
          const before = y < rect.top + rect.height / 2 ? row : row.nextSibling;
          if (before !== slot && before !== slot.nextSibling) {
            const siblings = Array.from(eventListEl.children).filter(el => el !== slot && el !== li);
            const tops = siblings.map(el => el.getBoundingClientRect().top);
            for (const el of siblings) el.getAnimations().filter(a => a.id === "calendar-shift").forEach(a => a.cancel());
            eventListEl.insertBefore(slot, before);
            if (!window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
              siblings.forEach((el, i) => {
                const shift = tops[i] - el.getBoundingClientRect().top;
                if (shift) el.animate([{ transform: "translateY(" + shift + "px)" }, { transform: "translateY(0)" }],
                  { id: "calendar-shift", duration: 230, easing: "cubic-bezier(.2,.8,.2,1)" });
              });
            }
          }
        }
        return hit;
      }
      function track(time) {
        if (!li.isConnected) { clean(); return; }
        const edge = Math.min(140, window.innerHeight * .22);
        const depth = y < edge ? (y - edge) / edge : Math.max(0, (y - window.innerHeight + edge) / edge);
        const dt = Math.min(32, time - (lastFrame ?? time));
        lastFrame = time;
        if (depth) window.scrollBy(0, Math.sign(depth) * Math.ceil(Math.min(1, depth * depth) * dt * .9));
        ghost.style.transform = "translate3d(" + (x - offsetX) + "px," + (y - offsetY) + "px,0)";
        locate(time);
        frame = requestAnimationFrame(track);
      }
      function clean() {
        calendarPress = false;
        clearTimeout(hold);
        cancelAnimationFrame(frame);
        listeners.abort();
        ghost?.remove();
        slot.remove();
        targetDay?.classList.remove("calendar-drop-target");
        li.classList.remove("calendar-drag-source");
      }
      function cancel() {
        clean();
        if (ghost && li.isConnected) { selectedCalendarDate = sourceDate; renderCalendar(); }
      }
      window.addEventListener("blur", cancel, options);
      li.addEventListener("contextmenu", e => e.preventDefault(), options);
      function contact(e) {
        if (touch) return Array.from(e.changedTouches).find(t => t.identifier === point.identifier);
        return e.pointerId === point.pointerId ? e : null;
      }
      document.addEventListener(touch ? "touchmove" : "pointermove", e => {
        const current = contact(e);
        if (!current) return;
        if (ghost && e.cancelable) e.preventDefault();
        x = current.clientX; y = current.clientY;
        if (!ghost && Math.hypot(x - point.clientX, y - point.clientY) > (mouse ? 4 : 8)) {
          if (mouse) startDrag();
          else cancel();
        }
      }, { ...options, capture: true, passive: false });
      document.addEventListener(touch ? "touchcancel" : "pointercancel", e => { if (contact(e)) cancel(); }, options);
      document.addEventListener(touch ? "touchend" : "pointerup", async e => {
        const current = contact(e);
        if (!current) return;
        if (!ghost || !li.isConnected) { clean(); return; }
        if (touch && e.cancelable) e.preventDefault();
        x = current.clientX; y = current.clientY;
        const hit = locate(performance.now());
        const date = targetDay?.dataset.dropDate || selectedCalendarDate;
        if (!targetDay && !eventListEl.contains(hit)) { cancel(); return; }
        if (date !== selectedCalendarDate) openDay(date);
        const keys = Array.from(eventListEl.children).filter(row => row !== li).map(row => row.dataset.calendarTask);
        slot.before(li);
        clean();
        try {
          if (date !== sourceDate) {
            await rescheduleTask(item, legacy, legacy ? date : date + item.event_at.slice(10, 16));
          }
          const orderKey = focusKey + ":calendar-order:" + date;
          const visible = new Set(keys);
          const all = calendarEvents.filter(task => eventDateKey(task) === date).map(task => "event-" + task.id)
            .concat(homeworkItems.filter(task => task.deadline === date).map(task => "homework-" + task.id));
          if (!all.includes(li.dataset.calendarTask)) all.push(li.dataset.calendarTask);
          const merged = (calendarOrders[date] || JSON.parse(localStorage.getItem(orderKey) || "[]")).filter(key => all.includes(key));
          // Keep hidden rows in their slots when a priority filter is active.
          for (const key of all) if (!merged.includes(key)) merged.push(key);
          let index = 0;
          const order = merged.map(key => visible.has(key) ? keys[index++] : key);
          await apiFetch("/api/calendar-order", { method: "PUT", body: JSON.stringify({ day: date, keys: order }) });
          calendarOrders[date] = order;
          if (date !== sourceDate) await loadHomework();
          else renderCalendar();
        } catch (err) {
          selectedCalendarDate = sourceDate;
          renderCalendar();
          setStatus(t("eventError") + err.message);
        }
      }, { ...options, passive: false });
    }
  }

  function rescheduleTask(item, legacy, value) {
    const payload = legacy ? Object.assign({}, item, { deadline: value }) : { event_at: value };
    const path = legacy ? "/api/homework/" + item.id : "/api/events/" + item.id + "/reschedule";
    return apiFetch(path, { method: "PUT", body: JSON.stringify(payload) });
  }

  function eventDateKey(item) {
    return item.event_at.slice(0, 10);
  }

  function renderCalendarEvent(item) {
    const li = document.createElement("li"); li.className = "item calendar-event" + (item.completed ? " is-done" : "");
    li.dataset.priority = taskPriority(item);
    const body = document.createElement("div"); body.className = "item-body";
    const title = document.createElement("p"); title.className = "item-title"; title.textContent = item.title;
    const details = document.createElement("p"); details.className = "item-deadline later";
    details.textContent = (item.all_day ? "" : item.event_at.slice(11, 16) + " · ") + (item.reminder_at ? t("reminderAtDisplay", { date: formatDate(item.reminder_at.slice(0, 10)), time: item.reminder_at.slice(11, 16) }) : t("noReminder"));
    body.append(title, details);
    body.appendChild(priorityBadge(item));
    appendFocus(body, "event", item);
    if (item.schedule_id) { const badge = document.createElement("p"); badge.className = "item-recurrence"; badge.textContent = "↻ " + t("scheduleOccurrence"); body.appendChild(badge); }
    if (item.completed && item.completed_at) { const done = document.createElement("p"); done.className = "item-completed"; done.textContent = t("doneDate", { date: formatDate(item.completed_at.slice(0, 10)) }); body.appendChild(done); }
    const actions = document.createElement("div"); actions.className = "item-actions";
    const complete = document.createElement("button"); complete.type = "button"; complete.className = "icon-action complete-button" + (item.completed ? " is-completed" : ""); complete.textContent = item.completed ? "↶" : "✓"; complete.setAttribute("aria-label", item.completed ? t("eventUndo") : t("eventDone"));
    complete.addEventListener("click", function () { apiFetch("/api/events/" + item.id + "/status", { method: "PUT", body: JSON.stringify({ completed: !item.completed }) }).then(refreshEvents).then(loadAnalytics).catch(function (err) { setStatus(t("statusError") + err.message); }); });
    const edit = document.createElement("button"); edit.type = "button"; edit.className = "icon-action edit-button"; edit.textContent = "✎"; edit.setAttribute("aria-label", t("editTaskAria"));
    edit.addEventListener("click", function () { openEventEditForm(item); });
    const remove = document.createElement("button"); remove.type = "button"; remove.className = "icon-action delete-button"; remove.textContent = "×"; remove.setAttribute("aria-label", t("deleteTaskAria"));
    remove.addEventListener("click", function () { askForConfirmation(t("eventDelete")).then(function (yes) { if (yes) apiFetch("/api/events/" + item.id, { method: "DELETE" }).then(refreshEvents).then(loadAnalytics).catch(function (err) { setStatus(t("eventError") + err.message); }); }); });
    actions.append(complete, edit);
    if (!item.completed) actions.appendChild(rescheduleButton(item, false));
    actions.append(remove); li.append(body, actions); return li;
  }

  function rescheduleButton(item, legacy) {
    const button = document.createElement("button");
    button.type = "button"; button.className = "icon-action";
    button.textContent = "↗"; button.title = button.ariaLabel = t("rescheduleTask");
    button.addEventListener("click", function () { openRescheduleDialog(item, legacy); });
    return button;
  }

  function openRescheduleDialog(item, legacy) {
    const dialog = document.createElement("dialog"); dialog.className = "confirm-dialog";
    const form = document.createElement("form"); form.className = "add-form";
    const title = document.createElement("p"); title.className = "form-title"; title.textContent = t("rescheduleTask") + ": " + item.title;
    const label = document.createElement("label"); label.textContent = t("eventDateTime");
    const input = document.createElement("input"); input.type = legacy ? "date" : "datetime-local"; input.required = true;
    input.value = legacy ? item.deadline : item.event_at.slice(0, 16); label.appendChild(input);
    const error = document.createElement("p"); error.className = "error"; error.setAttribute("role", "alert");
    const actions = document.createElement("div"); actions.className = "form-actions";
    const cancel = document.createElement("button"); cancel.type = "button"; cancel.className = "button secondary"; cancel.textContent = t("cancel");
    const save = document.createElement("button"); save.type = "submit"; save.className = "button primary"; save.textContent = t("save");
    cancel.addEventListener("click", function () { dialog.close(); });
    dialog.addEventListener("close", function () { dialog.remove(); });
    actions.append(cancel, save); form.append(title, label, error, actions); dialog.appendChild(form); document.body.appendChild(dialog);
    form.addEventListener("submit", function (event) {
      event.preventDefault(); save.disabled = true;
      rescheduleTask(item, legacy, input.value).then(function () {
        calendarMonth = input.value.slice(0, 7); selectedCalendarDate = input.value.slice(0, 10);
        dialog.close(); loadHomework();
      }).catch(function (err) { error.textContent = t("eventError") + err.message; save.disabled = false; });
    });
    dialog.showModal(); input.focus();
  }

  function weekdayName(day, short) {
    return new Date(2024, 0, day).toLocaleDateString(languageLocale(), { weekday: short ? "short" : "long" });
  }

  function renderScheduleDays(reset) {
    const saved = new Map(Array.from(eventScheduleDays.children).map(function (row) {
      return [Number(row.dataset.weekday), { checked: row.querySelector('input[type="checkbox"]').checked, time: row.querySelector('input[type="time"]').value }];
    }));
    const selectedDay = (new Date(selectedCalendarDate + "T12:00:00").getDay() + 6) % 7 + 1;
    eventScheduleDays.replaceChildren();
    for (let day = 1; day <= 7; day++) {
      const state = !reset && saved.get(day);
      const row = document.createElement("div"); row.className = "schedule-day"; row.dataset.weekday = String(day);
      const label = document.createElement("label");
      const check = document.createElement("input"); check.type = "checkbox"; check.checked = state ? state.checked : day === selectedDay;
      const name = document.createElement("span"); name.textContent = weekdayName(day, false);
      const clock = document.createElement("input"); clock.type = "time"; clock.value = state ? state.time : "09:00"; clock.required = check.checked; clock.disabled = !check.checked;
      clock.setAttribute("aria-label", weekdayName(day, false) + " · " + t("eventDateTime"));
      check.addEventListener("change", function () { clock.required = check.checked; clock.disabled = !check.checked; });
      label.append(check, name); row.append(label, clock); eventScheduleDays.appendChild(row);
    }
  }

  function updateEventScheduleMode() {
    const recurring = !editingEventId && eventPermanentInput.checked;
    eventOnceFields.classList.toggle("hidden", recurring); eventOnceFields.disabled = recurring;
    eventScheduleFields.classList.toggle("hidden", !recurring); eventScheduleFields.disabled = !recurring;
    eventPermanentInput.setAttribute("aria-expanded", String(recurring));
  }

  function renderPermanentSchedules() {
    permanentSchedulesEl.classList.toggle("hidden", eventSchedules.length === 0);
    permanentScheduleList.replaceChildren();
    eventSchedules.forEach(function (item) {
      const li = document.createElement("li"); li.className = "item schedule-card";
      const body = document.createElement("div"); body.className = "item-body";
      const title = document.createElement("p"); title.className = "item-title"; title.textContent = item.title;
      const times = document.createElement("p"); times.className = "schedule-summary";
      times.textContent = item.schedule.slice().sort(function (a,b) { return a.weekday-b.weekday; }).map(function (slot) { return weekdayName(slot.weekday, true) + " " + slot.time; }).join(" · ");
      const from = document.createElement("p"); from.className = "schedule-summary"; from.textContent = t("scheduleFrom", {month: formatMonth(item.month)});
      body.append(title, priorityBadge(item), times, from);
      const stop = document.createElement("button"); stop.type = "button"; stop.className = "button secondary"; stop.textContent = t("stopSchedule");
      stop.addEventListener("click", function () {
        askForConfirmation(t("stopScheduleConfirm")).then(function (yes) {
          if (!yes) return;
          stop.disabled = true;
          return apiFetch("/api/event-schedules/" + item.id, {method: "DELETE"}).then(loadHomework).catch(function (err) { stop.disabled = false; setStatus(t("eventError") + err.message); });
        });
      });
      li.append(body, stop); permanentScheduleList.appendChild(li);
    });
  }

  function openEventForm() {
    editingEventId = null;
    formEl.classList.add("hidden"); settingsFormEl.classList.add("hidden");
    eventFormEl.reset();
    eventPermanentToggle.classList.remove("hidden");
    const now = new Date();
    const currentMonth = now.getFullYear() + "-" + String(now.getMonth()+1).padStart(2,"0");
    eventScheduleMonth.min = currentMonth;
    eventScheduleMonth.max = (now.getFullYear()+1) + "-" + String(now.getMonth()+1).padStart(2,"0");
    eventScheduleMonth.value = calendarMonth < currentMonth ? currentMonth : calendarMonth;
    renderScheduleDays(true); updateEventScheduleMode();
    eventDateInput.value = selectedCalendarDate + "T09:00";
    eventReminderCustomized = false;
    updateDefaultEventReminder();
    eventErrorEl.classList.add("hidden"); eventErrorEl.textContent = "";
    eventFormEl.querySelector(".form-title").textContent = t("newEvent");
    eventFormEl.classList.remove("hidden"); eventTitleInput.focus();
  }

  function openEventEditForm(item) {
    formEl.classList.add("hidden"); settingsFormEl.classList.add("hidden");
    editingEventId = item.id;
    eventPermanentInput.checked = false; eventPermanentToggle.classList.add("hidden"); updateEventScheduleMode();
    eventTitleInput.value = item.title;
    eventPriorityInput.value = taskPriority(item);
    eventDateInput.value = item.event_at.slice(0, 16);
    eventReminderInput.value = item.reminder_at ? item.reminder_at.slice(0, 16) : "";
    eventReminderCustomized = eventReminderInput.value !== defaultEventReminder(eventDateInput.value);
    eventErrorEl.classList.add("hidden"); eventErrorEl.textContent = "";
    eventFormEl.querySelector(".form-title").textContent = t("editEvent");
    eventFormEl.classList.remove("hidden"); eventTitleInput.focus();
  }

  function submitEvent(event) {
    event.preventDefault();
    const recurring = !editingEventId && eventPermanentInput.checked;
    let payload = { title: eventTitleInput.value.trim(), priority: eventPriorityInput.value, event_at: eventDateInput.value, reminder_at: eventReminderInput.value };
    let destinationDate = payload.event_at.slice(0,10);
    if (recurring) {
      const slots = Array.from(eventScheduleDays.children).filter(function (row) { return row.querySelector('input[type="checkbox"]').checked; }).map(function (row) {
        return { weekday: Number(row.dataset.weekday), time: row.querySelector('input[type="time"]').value };
      });
      if (!slots.length || slots.some(function (slot) { return !slot.time; })) {
        eventErrorEl.textContent = t("scheduleChooseDay"); eventErrorEl.classList.remove("hidden"); return;
      }
      payload = { title: payload.title, priority: payload.priority, month: eventScheduleMonth.value, schedule: slots, reminder_minutes: eventScheduleReminder.value === "" ? null : Number(eventScheduleReminder.value) };
      if (!/^\d{4}-(0[1-9]|1[0-2])$/.test(payload.month)) { eventErrorEl.textContent = t("fillAll"); eventErrorEl.classList.remove("hidden"); return; }
      const parts = payload.month.split("-").map(Number);
      const first = new Date(parts[0],parts[1]-1,1);
      while (!slots.some(function (slot) { return slot.weekday === (first.getDay()+6)%7+1; })) first.setDate(first.getDate()+1);
      destinationDate = payload.month + "-" + String(first.getDate()).padStart(2,"0");
    }
    if (!payload.title || (recurring ? !payload.month : !payload.event_at)) { eventErrorEl.textContent = t("fillAll"); eventErrorEl.classList.remove("hidden"); return; }
    const url = recurring ? "/api/event-schedules" : editingEventId ? "/api/events/" + editingEventId : "/api/events";
    const submit = eventFormEl.querySelector('button[type="submit"]');
    if (submit.disabled) return;
    submit.disabled = true; eventErrorEl.classList.add("hidden");
    apiFetch(url, { method: editingEventId ? "PUT" : "POST", body: JSON.stringify(payload) }).then(function () {
      editingEventId = null;
      priorityFilter.value = "all";
      eventFormEl.classList.add("hidden"); calendarMonth = destinationDate.slice(0,7); selectedCalendarDate = destinationDate; return loadHomework();
    }).catch(function (err) { eventErrorEl.textContent = t("eventError") + err.message; eventErrorEl.classList.remove("hidden"); }).finally(function () { submit.disabled = false; });
  }

  function updateDefaultEventReminder() {
    if (!eventReminderCustomized) eventReminderInput.value = defaultEventReminder(eventDateInput.value);
  }

  function defaultEventReminder(eventDateTime) {
    const date = new Date(eventDateTime);
    if (Number.isNaN(date.getTime())) return "";
    date.setHours(date.getHours() - 1);
    return date.getFullYear() + "-" + String(date.getMonth() + 1).padStart(2, "0") + "-" + String(date.getDate()).padStart(2, "0") + "T" + String(date.getHours()).padStart(2, "0") + ":" + String(date.getMinutes()).padStart(2, "0");
  }

  function refreshEvents() { return fetchCalendarEvents().then(function (items) { calendarEvents = items || []; renderCalendar(); }); }

  function emptyMessage() {
    if (priorityFilter.value !== "all" || noteFilter.value.trim()) return t("noFilteredTasks");
    if (currentSection === "completed") return t("noArchive");
    if (currentSection === "overdue") return t("noOverdue");
    return t("noUncompleted");
  }

  function renderAnalytics(data) {
    analyticsData = data;
    statCompletedEl.textContent = data.completed_this_week || 0;
    const done = data.completed_this_month || 0;
    const target = data.previous_month_total || 0;
    const progress = target ? Math.min(done / target, 1) : 0;
    monthProgressCountEl.textContent = target ? done + "/" + target : done + "/—";
    monthProgressEl.style.setProperty("--progress", (progress * 100) + "%");
    monthProgressEl.dataset.level = progress >= 1 ? "done" : progress >= .5 ? "half" : "low";
    statOnTimeEl.textContent = data.completed_on_time || 0;
    statLateEl.textContent = data.completed_late || 0;
    statUncompletedEl.textContent = data.uncompleted || 0;
    statOverdueEl.textContent = data.overdue || 0;
    weekRangeEl.textContent = t("weekRange", { from: formatDate(data.week_start), to: formatDate(data.week_end) });
    selectedMonth = data.month;
    monthPickerEl.value = data.month;
    updateMonthPickerLabel();
    monthPickerEl.max = data.current_month;
    monthNextEl.disabled = data.month >= data.current_month;
    monthChartTitleEl.textContent = t("monthGraphTitle", { month: formatMonth(data.month) });
    renderLineChart(weekChartEl, data.week_days || [], true);
    renderLineChart(monthChartEl, data.month_days || [], false);
  }

  function fetchAnalytics() {
    const path = selectedMonth ? "/api/analytics?month=" + encodeURIComponent(selectedMonth) : "/api/analytics";
    return apiFetch(path);
  }

  function loadAnalytics() {
    return fetchAnalytics()
      .then(renderAnalytics)
      .catch(function (err) { setStatus(t("loadAnalyticsError") + err.message); });
  }

  function shiftSelectedMonth(amount) {
    if (!selectedMonth) return;
    const parts = selectedMonth.split("-");
    const date = new Date(Number(parts[0]), Number(parts[1]) - 1 + amount, 1);
    selectedMonth = date.getFullYear() + "-" + String(date.getMonth() + 1).padStart(2, "0");
    monthPickerEl.value = selectedMonth;
    updateMonthPickerLabel();
    loadAnalytics();
  }

  function updateMonthPickerLabel() {
    if (selectedMonth) monthPickerLabelEl.textContent = formatMonth(selectedMonth);
  }

  function formatMonth(month) {
    const parts = month.split("-");
    return new Date(Number(parts[0]), Number(parts[1]) - 1, 1)
      .toLocaleDateString(languageLocale(), { month: "long", year: "numeric" });
  }

  function languageLocale() {
    return { ru: "ru-RU", en: "en-US", zh: "zh-CN", es: "es-ES", ar: "ar", hy: "hy-AM" }[language] || "en-US";
  }

  function telegramLanguage() {
    const code = tg && tg.initDataUnsafe && tg.initDataUnsafe.user
      ? String(tg.initDataUnsafe.user.language_code || "").toLowerCase().split(/[-_]/)[0]
      : "";
    return ["ru", "en", "zh", "es", "ar", "hy"].includes(code) ? code : "en";
  }

  function renderLineChart(container, days, showWeekday) {
    const namespace = "http://www.w3.org/2000/svg";
    const width = showWeekday ? 520 : Math.max(520, days.length * 24);
    const height = 210;
    const left = 38;
    const right = width - 14;
    const top = 18;
    const bottom = height - 34;
    const max = Math.max(1, ...days.map(function (day) { return day.count; }));
    const svg = document.createElementNS(namespace, "svg");
    svg.setAttribute("viewBox", "0 0 " + width + " " + height);
    svg.setAttribute("role", "group");
    svg.setAttribute("aria-label", t(showWeekday ? "weekChartAria" : "monthChartAria"));
    if (showWeekday) {
      svg.setAttribute("preserveAspectRatio", "none");
    } else {
      svg.style.width = width + "px";
    }

    (max < 2 ? [0, max] : [0, max / 2, max]).forEach(function (value) {
      const y = bottom - value / max * (bottom - top);
      const gridLine = document.createElementNS(namespace, "line");
      gridLine.setAttribute("x1", left);
      gridLine.setAttribute("x2", right);
      gridLine.setAttribute("y1", y);
      gridLine.setAttribute("y2", y);
      gridLine.setAttribute("class", "chart-grid-line");
      svg.appendChild(gridLine);

      const axisLabel = document.createElementNS(namespace, "text");
      axisLabel.setAttribute("x", left - 8);
      axisLabel.setAttribute("y", y + 4);
      axisLabel.setAttribute("text-anchor", "end");
      axisLabel.setAttribute("class", "chart-axis-label");
      axisLabel.textContent = Math.round(value);
      svg.appendChild(axisLabel);
    });

    const points = days.map(function (day, index) {
      const x = days.length <= 1 ? (left + right) / 2 : left + index * (right - left) / (days.length - 1);
      const y = bottom - day.count / max * (bottom - top);
      return { day: day, x: x, y: y };
    });
    const line = document.createElementNS(namespace, "polyline");
    line.setAttribute("points", points.map(function (point) { return point.x + "," + point.y; }).join(" "));
    line.setAttribute("class", "chart-line");
    svg.appendChild(line);

    points.forEach(function (point, index) {
      const circle = document.createElementNS(namespace, "circle");
      circle.setAttribute("cx", point.x);
      circle.setAttribute("cy", point.y);
      circle.setAttribute("r", showWeekday ? 6 : 5);
      circle.setAttribute("class", "chart-point");
      circle.setAttribute("role", "button");
      circle.setAttribute("tabindex", "0");
      circle.setAttribute("aria-label", t("chartCount", { date: formatDate(point.day.date), count: point.day.count }));
      const title = document.createElementNS(namespace, "title");
      title.textContent = t("chartCount", { date: formatDate(point.day.date), count: point.day.count });
      circle.appendChild(title);
      circle.addEventListener("click", function () { loadAnalyticsDay(point.day.date); });
      circle.addEventListener("keydown", function (event) { if (event.key === "Enter" || event.key === " ") { event.preventDefault(); loadAnalyticsDay(point.day.date); } });
      svg.appendChild(circle);

      const dateParts = point.day.date.split("-").map(Number);
      const date = new Date(dateParts[0], dateParts[1] - 1, dateParts[2]);
      const showMonthLabel = index === 0 || index === points.length - 1 || date.getDate() % 5 === 0;
      if (showWeekday || showMonthLabel) {
        const label = document.createElementNS(namespace, "text");
        label.setAttribute("x", point.x);
        label.setAttribute("y", height - 9);
        label.setAttribute("text-anchor", "middle");
        label.setAttribute("class", "chart-date-label");
        label.textContent = showWeekday
          ? date.toLocaleDateString(languageLocale(), { weekday: "short" })
          : String(date.getDate());
        svg.appendChild(label);
      }
    });

    container.replaceChildren(svg);
  }

  function loadAnalyticsDay(date) {
    loadAnalyticsList("/api/analytics/day?date=" + encodeURIComponent(date), t("dayTasksTitle", { date: formatDate(date) }));
  }

  function loadAnalyticsList(path, heading) {
    const request = ++analyticsListRequest;
    analyticsDayTitleEl.textContent = heading;
    analyticsDayListEl.replaceChildren();
    analyticsDayEmptyEl.textContent = t("loading");
    analyticsDayEmptyEl.classList.remove("hidden");
    if (!analyticsDayDialogEl.open) analyticsDayDialogEl.showModal();
    analyticsDayDialogEl.scrollTop = 0;
    apiFetch(path).then(function (items) {
      if (request !== analyticsListRequest || !analyticsDayDialogEl.open) return;
      analyticsDayTitleEl.textContent = heading + " · " + items.length;
      analyticsDayEmptyEl.classList.toggle("hidden", items.length > 0);
      analyticsDayEmptyEl.textContent = t(path.includes("/day?") ? "noDayTasks" : "emptyMetric");
      items.forEach(function (item) {
        const li = document.createElement("li"); li.className = "item";
        const body = document.createElement("div"); body.className = "item-body";
        const title = document.createElement("p"); title.className = "item-title"; title.textContent = item.title;
        const meta = document.createElement("p"); meta.className = "item-completed";
        meta.textContent = item.completed_at
          ? t(item.kind === "event" ? "completedEvent" : "completedTask") + " · " + formatDate(item.completed_at.slice(0, 10)) + " " + item.completed_at.slice(11, 16)
          : t("deadline") + " · " + formatDate(item.deadline);
        body.append(title, meta);
        if (item.subject) { const subject = document.createElement("p"); subject.className = "item-subject"; subject.textContent = item.subject; body.insertBefore(subject, title); }
        li.appendChild(body);
        analyticsDayListEl.appendChild(li);
        if (!item.completed_at) return;
        const actions = document.createElement("div"); actions.className = "item-actions";
        const undo = document.createElement("button"); undo.type = "button"; undo.className = "icon-action complete-button is-completed"; undo.textContent = "↶"; undo.setAttribute("aria-label", t("restoreTask"));
        undo.addEventListener("click", function () {
          const url = item.kind === "event" ? "/api/events/" + item.id + "/status" : "/api/homework/" + item.id + "/status";
          undo.disabled = true;
          apiFetch(url, { method: "PUT", body: JSON.stringify({ completed: false }) }).then(loadHomework).then(function () {
            if (request === analyticsListRequest && analyticsDayDialogEl.open) loadAnalyticsList(path, heading);
          }).catch(function (err) { undo.disabled = false; setStatus(t("statusError") + err.message); });
        });
        actions.appendChild(undo); li.appendChild(actions);
      });
    }).catch(function (err) {
      if (request === analyticsListRequest) analyticsDayEmptyEl.textContent = t("loadAnalyticsError") + err.message;
    });
  }

  function renderItem(item) {
    const li = document.createElement("li");
    li.className = "item";
    li.dataset.taskId = String(item.id);
    li.dataset.priority = taskPriority(item);
    if (currentSection !== "calendar") enableTaskReordering(li, item);

    const body = document.createElement("div");
    body.className = "item-body";

    const subject = document.createElement("p");
    subject.className = "item-subject";
    subject.textContent = item.subject;

    const title = document.createElement("p");
    title.className = "item-title";
    title.textContent = item.title;

    const deadline = document.createElement("p");
    deadline.className = "item-deadline " + (item.completed ? "completed" : deadlineClass(item.days_left));
    deadline.textContent = item.completed ? formatDate(item.deadline) : formatDeadline(item.deadline, item.days_left);

    if (item.subject) body.appendChild(subject);
    body.appendChild(title);
    if (item.recurrence) { const repeat = document.createElement("p"); repeat.className = "item-recurrence"; repeat.textContent = "↻ " + t("recurrenceBadge"); body.appendChild(repeat); }
    body.appendChild(deadline);
    appendFocus(body, "homework", item);
    const priority = document.createElement("p"); priority.className = "item-priority priority-" + (item.priority || "medium"); priority.textContent = t("priority" + (item.priority || "medium").charAt(0).toUpperCase() + (item.priority || "medium").slice(1)); body.appendChild(priority);
    if (item.note) { const note = document.createElement("p"); note.className = "item-note"; note.textContent = item.note; body.appendChild(note); }

    if (item.completed) {
      const completedDate = document.createElement("p");
      completedDate.className = "item-completed";
      completedDate.textContent = item.completed_at ? t("doneDate", { date: formatDate(item.completed_at) }) : t("done");
      body.appendChild(completedDate);
    }

    const actions = document.createElement("div");
    actions.className = "item-actions";

    const completeButton = document.createElement("button");
    completeButton.className = "icon-action complete-button" + (item.completed ? " is-completed" : "");
    completeButton.type = "button";
    completeButton.setAttribute("aria-label", item.completed ? t("undoDone") : t("markDone"));
    completeButton.textContent = item.completed ? "↶" : "✓";
    completeButton.addEventListener("click", function () {
      apiFetch("/api/homework/" + item.id + "/status", {
        method: "PUT",
        body: JSON.stringify({ completed: !item.completed }),
      }).then(function () {
        haptic("notificationSuccess");
        loadHomework();
      }).catch(function (err) {
        setStatus(t("statusError") + err.message);
      });
    });

    const editButton = document.createElement("button");
    editButton.className = "icon-action edit-button";
    editButton.type = "button";
    editButton.setAttribute("aria-label", t("editTaskAria"));
    editButton.textContent = "✎";
    editButton.addEventListener("click", function () {
      openEditForm(item);
    });

    const deleteButton = document.createElement("button");
    deleteButton.className = "icon-action delete-button";
    deleteButton.type = "button";
    deleteButton.setAttribute("aria-label", t("deleteTaskAria"));
    deleteButton.textContent = "✕";
    deleteButton.addEventListener("click", function () {
      deleteHomework(item.id, li);
    });

    actions.appendChild(completeButton);
    if (!item.completed) actions.appendChild(editButton);
    if (!item.completed) actions.appendChild(rescheduleButton(item, true));
    actions.appendChild(deleteButton);

    li.appendChild(body);
    li.appendChild(actions);
    return li;
  }

  function formatDate(dateStr) {
    const parts = dateStr.split("-");
    const date = new Date(Number(parts[0]), Number(parts[1]) - 1, Number(parts[2]));
    return date.toLocaleDateString(languageLocale(), { year: "numeric", month: "2-digit", day: "2-digit" });
  }

  function deadlineClass(daysLeft) {
    if (daysLeft < 0) return "overdue";
    if (daysLeft === 0) return "today";
    if (daysLeft <= 2) return "soon";
    return "later";
  }

  function formatDeadline(dateStr, daysLeft) {
    const formatted = formatDate(dateStr);
    if (daysLeft < 0) {
      const overdueDays = -daysLeft;
      return formatted + " — " + t("overdueBy", { days: overdueDays, unit: dayUnit(overdueDays) });
    }
    if (daysLeft === 0) return formatted + " — " + t("dueToday");
    return formatted + " — " + t("daysLeft", { days: daysLeft, unit: dayUnit(daysLeft) });
  }

  function dayUnit(days) {
    if (language === "en") return days === 1 ? t("dayUnitOne") : t("dayUnit");
    if (language !== "ru") return days === 1 ? t("dayUnitOne") : t("dayUnit");
    const remainder = days % 10;
    const lastTwo = days % 100;
    if (remainder === 1 && lastTwo !== 11) return t("dayUnitOne");
    if (remainder >= 2 && remainder <= 4 && (lastTwo < 12 || lastTwo > 14)) return t("dayUnitFew");
    return t("dayUnit");
  }

  function askForConfirmation(message) {
    return showInAppConfirmation(message);
  }

  function showInAppConfirmation(message) {
    return new Promise(function (resolve) {
      const dialog = document.createElement("dialog");
      dialog.className = "confirm-dialog";
      const content = document.createElement("section");
      content.className = "add-form confirm-dialog-content";
      const text = document.createElement("p");
      text.className = "confirm-dialog-message";
      text.textContent = message;
      const actions = document.createElement("div");
      actions.className = "form-actions";
      const cancel = document.createElement("button");
      cancel.type = "button";
      cancel.className = "button secondary";
      cancel.textContent = t("cancel");
      cancel.addEventListener("click", function () { dialog.close("cancel"); });
      const confirm = document.createElement("button");
      confirm.type = "button";
      confirm.className = "button primary";
      confirm.textContent = t("deleteTaskAria");
      confirm.addEventListener("click", function () { dialog.close("confirm"); });
      actions.append(cancel, confirm);
      content.append(text, actions);
      dialog.appendChild(content);
      dialog.addEventListener("close", function () {
        resolve(dialog.returnValue === "confirm");
        dialog.remove();
      }, { once: true });
      document.body.appendChild(dialog);
      dialog.showModal();
    });
  }

  let refreshInFlight = null;
  function renewWebSession() {
    if (!refreshInFlight) {
      refreshInFlight = fetch("/api/auth/refresh", {method:"POST", credentials:"same-origin"}).then(function (response) {
        if (!response.ok) throw new Error(t("sessionExpired"));
        return response.json();
      }).then(function (renewed) {
        localStorage.setItem("access_token", renewed.access_token);
        localStorage.setItem("telegram_linked", String(renewed.telegram_linked));
        configureWebActions();
        return renewed.access_token;
      }).catch(function (err) {
        localStorage.removeItem("access_token"); localStorage.removeItem("telegram_linked"); throw err;
      }).finally(function () { refreshInFlight = null; });
    }
    return refreshInFlight;
  }

  function apiFetch(path, options) {
    options = options || {};
    options.headers = Object.assign({}, options.headers, {"Content-Type": "application/json"});
    const webToken = localStorage.getItem("access_token");
    if (webToken) options.headers.Authorization = "Bearer " + webToken;
    else options.headers["X-Telegram-Init-Data"] = initData;
    return fetch(path, options).then(function (resp) {
      if (resp.status === 401 && webToken) {
        return renewWebSession().then(function (accessToken) {
          options.headers.Authorization = "Bearer " + accessToken;
          return fetch(path, options);
        }).catch(function (err) {
          if (initData) {
            delete options.headers.Authorization;
            options.headers["X-Telegram-Init-Data"] = initData;
            return fetch(path, options);
          }
          location.href = "/";
          throw err;
        });
      }
      return resp;
    }).then(function (resp) {
      if (resp.status === 204) return null;
      if (!resp.ok) {
        return resp.text().then(function (text) {
          throw new Error(text || ("HTTP " + resp.status));
        });
      }
      return resp.json();
    });
  }

  function setStatus(text) {
    statusEl.textContent = text;
  }

  function t(key, values) {
    let value = (translations[language] && translations[language][key]) || translations.ru[key] || key;
    Object.keys(values || {}).forEach(function (name) {
      value = value.replace("{" + name + "}", values[name]);
    });
    return value;
  }

  function applyLanguage() {
    const locale = languageLocale();
    document.documentElement.lang = locale;
    document.documentElement.dir = language === "ar" ? "rtl" : "ltr";
    // Native date/month controls can use the control's own language instead
    // of inheriting the document language in some browsers.
    deadlineInput.lang = locale;
    monthPickerEl.lang = locale;
    updateDeadlineDisplay();
    updateTaskReminderDisplay();
    document.title = t("appTitle");
    document.querySelectorAll("[data-i18n]").forEach(function (element) {
      element.textContent = t(element.dataset.i18n);
    });
    document.querySelectorAll("[data-i18n-aria]").forEach(function (element) {
      element.setAttribute("aria-label", t(element.dataset.i18nAria));
    });
    document.querySelectorAll("[data-i18n-placeholder]").forEach(function (element) {
      element.setAttribute("placeholder", t(element.dataset.i18nPlaceholder));
    });
    document.querySelectorAll("[data-i18n-title]").forEach(function (element) {
      element.title = t(element.dataset.i18nTitle);
    });
    languageSelectEl.value = language;
    paintFocus();
    renderScheduleDays(false);
    addToggleEl.setAttribute("aria-label", t("addEvent"));
    updateMonthPickerLabel();
    if (editingId) {
      formTitleEl.textContent = t("editTask", { id: editingId });
      formEl.querySelector('button[type="submit"]').textContent = t("saveChanges");
    }
    renderCurrentSection();
    if (analyticsData) renderAnalytics(analyticsData);
  }

  function showFormError(text) {
    formErrorEl.textContent = text;
    formErrorEl.classList.remove("hidden");
  }

  function hideFormError() {
    formErrorEl.classList.add("hidden");
    formErrorEl.textContent = "";
  }

  function showSettingsError(text) {
    settingsErrorEl.textContent = text;
    settingsErrorEl.classList.remove("hidden");
  }

  function hideSettingsError() {
    settingsErrorEl.classList.add("hidden");
    settingsErrorEl.textContent = "";
  }

  function haptic(type) {
    if (tg && tg.HapticFeedback && tg.HapticFeedback.notificationOccurred) {
      tg.HapticFeedback.notificationOccurred(type === "notificationSuccess" ? "success" : "error");
    }
  }

  applyLanguage();
})();
