# Устойчивость двухуровневого управления ресурсами микросервисов при переменной нагрузке

Запрос пользователя в микросервисном приложении проходит через несколько сервисов, а процессорное время Kubernetes выделяет каждому из них отдельно. Контроллеры ресурсов, например Autothrottle (NSDI 2024), переводят общую цель по задержке в лимиты CPU для отдельных сервисов. При этом они опираются на метрики, которые приходят с опозданием, и меняют лимиты через фиксированные интервалы. При резком скачке нагрузки такой контроллер может отреагировать поздно или начать раскачиваться, то повышая, то снижая лимиты.

Цель работы — измерить этот эффект на стенде из нескольких связанных сервисов. Двухуровневый контроллер сравнивается с постоянными лимитами CPU при ступенчатой, импульсной и волнообразной нагрузке. Сравнение идёт по хвостовой задержке (P95/P99), нарушениям SLO, расходу процессорного времени и частоте изменения лимитов. Подробная постановка задачи — в [docs/postanovka_zadachi.md](docs/postanovka_zadachi.md).

## Структура

```
.
├── docs/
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
└── 04_agentic_workloads/
    ├── nir-04-agentic-workloads.md
    └── nir-04-review-materials.md
```

[Задание № 4: управление ресурсами для агентных нагрузок](04_agentic_workloads/nir-04-agentic-workloads.md) · [Материалы обзора](04_agentic_workloads/nir-04-review-materials.md)
