package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/RedHatInsights/widget-layout-backend/api"
	"github.com/RedHatInsights/widget-layout-backend/pkg/service"
	"github.com/stretchr/testify/require"
)

func TestI18nMetadataPassthrough(t *testing.T) {
	widgetFixture, err := os.ReadFile("testdata/operator-localized/widget-registry.json")
	require.NoError(t, err)
	templateFixture, err := os.ReadFile("testdata/operator-localized/base-widget-dashboard-templates.json")
	require.NoError(t, err)

	// Guard the fixtures: the round-trip check below would pass vacuously if
	// they were regenerated without locales and lost the keys.
	require.Contains(t, string(widgetFixture), `"frontendRef": "rbac"`)
	require.Contains(t, string(widgetFixture), `"i18nKey": "widget.rbac.landing.rbacwidget.default"`)
	require.Contains(t, string(templateFixture), `"frontendRef": "rbac"`)
	require.Contains(t, string(templateFixture), `"i18nKey": "widgetLayout.rbac.rbacLanding"`)

	tests := []struct {
		name           string
		widgetConfig   string
		templateConfig string
		widgetKey      string
		templateName   string
	}{
		{
			name:           "localized operator fixtures",
			widgetConfig:   string(widgetFixture),
			templateConfig: string(templateFixture),
			widgetKey:      "landing-./RbacWidget",
			templateName:   "rbac-rbacLanding",
		},
		{
			name:           "legacy config without metadata",
			widgetConfig:   `[{"scope":"insights","module":"dashboard-widget","config":{"title":"Overview"},"defaults":{"w":2,"h":3,"maxH":6,"minH":1}}]`,
			templateConfig: `[{"name":"test-template","displayName":"Test Template","templateConfig":{"sm":[],"md":[],"lg":[],"xl":[]}}]`,
			widgetKey:      "insights-dashboard-widget",
			templateName:   "test-template",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			originalWidgets, originalTemplates := service.WidgetMappingRegistry, service.BaseTemplateRegistry
			t.Cleanup(func() {
				service.WidgetMappingRegistry = originalWidgets
				service.BaseTemplateRegistry = originalTemplates
			})
			service.WidgetMappingRegistry = api.WidgetMappingRegistry{}
			service.BaseTemplateRegistry = api.BaseWidgetDashboardTemplateRegistry{}
			require.NoError(t, service.LoadWidgetMappingsFromConfig(tt.widgetConfig))
			require.NoError(t, service.LoadBaseTemplatesFromConfig(tt.templateConfig))

			// Compare raw JSON so missing, null, or renamed fields don't compare equal.
			var wantWidgets, wantTemplates []map[string]any
			require.NoError(t, json.Unmarshal([]byte(tt.widgetConfig), &wantWidgets))
			require.NoError(t, json.Unmarshal([]byte(tt.templateConfig), &wantTemplates))
			require.Len(t, wantWidgets, 1)
			require.Len(t, wantTemplates, 1)

			server := setupRouter()
			t.Run("widget mapping", func(t *testing.T) {
				w := httptest.NewRecorder()
				server.GetWidgetMapping(w, httptest.NewRequest(http.MethodGet, "/widget-mapping", nil))
				require.Equal(t, http.StatusOK, w.Code)

				var response struct {
					Data map[string]map[string]any `json:"data"`
				}
				require.NoError(t, json.NewDecoder(w.Body).Decode(&response))
				require.Equal(t, map[string]map[string]any{tt.widgetKey: wantWidgets[0]}, response.Data)
			})
			t.Run("base template list", func(t *testing.T) {
				w := httptest.NewRecorder()
				server.GetBaseWidgetDashboardTemplates(w, httptest.NewRequest(http.MethodGet, "/base-templates", nil))
				require.Equal(t, http.StatusOK, w.Code)

				var response struct {
					Data []map[string]any `json:"data"`
				}
				require.NoError(t, json.NewDecoder(w.Body).Decode(&response))
				require.Equal(t, wantTemplates, response.Data)
			})
			t.Run("base template by name", func(t *testing.T) {
				w := httptest.NewRecorder()
				req := httptest.NewRequest(http.MethodGet, "/base-templates/"+tt.templateName, nil)
				server.GetBaseWidgetDashboardTemplateByName(w, req, tt.templateName)
				require.Equal(t, http.StatusOK, w.Code)

				var response map[string]any
				require.NoError(t, json.NewDecoder(w.Body).Decode(&response))
				require.Equal(t, wantTemplates[0], response)
			})
		})
	}
}
