# Управление ресурсами для агентных нагрузок

Исследуем, как по структуре одной агентной задачи выбрать порядок выполнения зависимых вызовов. Пример из работы № 4 - распознавание документа, в котором одна колонка требует повторной проверки.

[Текущая постановка НИР](docs/postanovka_zadachi.md) · [Задание № 5 и результаты расчёта](05_graph_scheduling/README.md) · [Исходная постановка от 03.11.2026](docs/postanovka_2026-11-03.md)

В работах № 1 и 2 разобраны микросервисы и многоагентные системы. Работа № 3 посвящена координации, работа № 4 связывает её с распределением ресурсов. В работе № 5 приведён первый расчёт расписаний на Go. Распределённый стенд описан в плане экспериментов.

## Структура

```
.
├── docs/
│   ├── postanovka_2026-11-03.md
│   └── postanovka_zadachi.md
├── sources/
│   └── bibliography.md
├── tools/
│   ├── style_check.py
│   └── lt_check.py
├── 01_history_and_features/
│   ├── 01_istoriya_mikroservisov.md
│   ├── 02_osobennosti_i_problemy.md
│   ├── 03_plan_lektsii.md
│   └── 04_otchet.md
├── 02_multi_agent_system_history_and_features/
│   ├── 01_istoriya_mas.md
│   ├── 02_osobennosti_i_problemy_mas.md
│   ├── 03_sravnenie_s_mikroservisami.md
│   └── 04_plan_lektsii.md
├── 03_coordination_problems/
│   ├── 01_mikroservisy.md
│   ├── 02_mnogoagentnye_sistemy.md
│   ├── 03_itog_i_napravleniya.md
│   └── 04_plan_lektsii.md
├── cmd/pilot/
├── go.mod
├── 05_graph_scheduling/
└── 04_agentic_workloads/
    ├── nir-04-agentic-workloads.md
    └── nir-04-review-materials.md
```

[Задание № 4: управление ресурсами для агентных нагрузок](04_agentic_workloads/nir-04-agentic-workloads.md) · [Материалы обзора](04_agentic_workloads/nir-04-review-materials.md)
