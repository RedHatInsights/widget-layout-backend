# Localized frontend-operator config

These golden files are copied verbatim from
[`tests/fixtures/localization/`](https://github.com/RedHatInsights/frontend-operator/tree/747a445a869c6520a4f9e4ac6ea62da21010c59c/tests/fixtures/localization)
in frontend-operator at commit `747a445`. The operator's `TestLocaleFixture`
produces them with `setupWidgetRegistry` and
`setupBaseWidgetDashboardTemplates`, the same functions that write the
`widget-registry-cfg` and `base-widget-dashboard-templates-cfg` ConfigMaps.

To refresh them, run `UPDATE_FIXTURES=1 go test ./controllers -run TestLocaleFixture`
in frontend-operator, then copy `widget-registry.json` and
`base-widget-dashboard-templates.json` from that directory into this one.
