# Управление ресурсами для агентных нагрузок

На странице две колонки. Одну можно сразу отправить в вёрстку, а во второй после распознавания придётся восстановить таблицу. Какую колонку поручить быстрой машине? Ответ зависит от того, сколько работы останется после первого вызова и что произойдёт при ошибке распознавания.

В репозитории есть стенд на Go для таких экспериментов. Он исполняет одну задачу за раз, записывает назначения и сравнивает время завершения с нижней границей. Четыре стратегии получают одинаковые графы. Будущие повторы скрыты от планировщика.

- [Запустить стенд и отправить первый граф](docs/mvp.md)
- [Посмотреть результаты и правило выбора](docs/experiments.md)
- [Разобраться в функциях и HTTP-запросах](docs/functions.md)
- [Прочитать математическую постановку](docs/postanovka_zadachi.md)

## Как менялась задача

В первых двух работах разобраны микросервисы и многоагентные системы. Третья работа посвящена координации. В четвёртой появился пример с распознаванием документов. В [работе № 5](05_graph_scheduling/README.md) разобраны расписания в виртуальном времени. [Первоначальная постановка](docs/postanovka_2026-11-03.md) сохранилась для сравнения.

## Структура

```
.
├── Dockerfile
├── compose.yaml
├── examples/
├── internal/model/
├── cmd/lab/
├── cmd/experiment/
├── docs/
│   ├── mvp.md
│   ├── functions.md
│   ├── experiments.md
│   ├── postanovka_2026-11-03.md
│   └── postanovka_zadachi.md
├── sources/
│   └── bibliography.md
├── tools/
│   ├── series.py
│   ├── rule.py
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
