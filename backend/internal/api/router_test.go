package api

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
)

func TestRouterRegistersAllNonAuthRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := NewRouter(nil)
	routes := make(map[string]bool)
	for _, route := range router.Routes() {
		routes[route.Method+" "+route.Path] = true
	}

	expected := []string{
		"GET /health", "GET /api/v1/health",
		"GET /api/v1/agencies", "POST /api/v1/agencies", "GET /api/v1/agencies/:id", "PUT /api/v1/agencies/:id", "PATCH /api/v1/agencies/:id", "DELETE /api/v1/agencies/:id",
		"GET /api/v1/units", "POST /api/v1/units", "GET /api/v1/units/:id", "PUT /api/v1/units/:id", "PATCH /api/v1/units/:id", "DELETE /api/v1/units/:id",
		"GET /api/v1/assets", "POST /api/v1/assets", "GET /api/v1/assets/:id", "PUT /api/v1/assets/:id", "PATCH /api/v1/assets/:id", "DELETE /api/v1/assets/:id",
		"GET /api/v1/people-in-charge", "POST /api/v1/people-in-charge",
		"GET /api/v1/agencies/:id/units",
		"GET /api/v1/agencies/:id/assets", "GET /api/v1/units/:id/assets", "GET /api/v1/assets/inactive", "GET /api/v1/assets/active",
		"GET /api/v1/reports/assets/summary", "GET /api/v1/reports/assets/by-agency", "GET /api/v1/reports/assets/by-condition", "GET /api/v1/reports/assets/by-unit", "GET /api/v1/reports/assets/by-person-in-charge", "GET /api/v1/reports/assets/acquisitions",
	}
	for _, route := range expected {
		if !routes[route] {
			t.Errorf("missing route %s", route)
		}
	}
	for _, route := range []string{
		"GET /api/v1/orgaos", "POST /api/v1/orgaos", "GET /api/v1/unidades", "POST /api/v1/unidades", "GET /api/v1/bens", "POST /api/v1/bens",
		"GET /api/v1/orgaos/:id/bens", "GET /api/v1/unidades/:id/bens", "GET /api/v1/bens/baixados", "GET /api/v1/bens/ativos",
		"GET /api/v1/relatorios/bens/resumo", "GET /api/v1/relatorios/bens/por-orgao", "GET /api/v1/relatorios/bens/por-estado", "GET /api/v1/relatorios/bens/por-unidade", "GET /api/v1/relatorios/bens/por-usuario", "GET /api/v1/relatorios/bens/aquisicoes",
		"GET /api/v1/users", "POST /api/v1/users", "GET /api/v1/users/:id",
		"PUT /api/v1/users/:id", "PATCH /api/v1/users/:id", "DELETE /api/v1/users/:id",
		"GET /api/v1/users/:id/assets", "GET /api/v1/agencies/:id/users", "GET /api/v1/units/:id/users",
	} {
		if routes[route] {
			t.Errorf("removed route is still registered: %s", route)
		}
	}
}

func TestListPeopleInCharge(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, name, email FROM people_in_charge ORDER BY id")).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "email"}).
			AddRow("9ac28a0f-92d2-4dcf-b20a-d6c78377b6dc", "Ana Souza", "ana@example.com"))

	response := httptest.NewRecorder()
	NewRouter(db).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/people-in-charge", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d %s", response.Code, response.Body.String())
	}
	if response.Body.String() != `[{"email":"ana@example.com","id":"9ac28a0f-92d2-4dcf-b20a-d6c78377b6dc","name":"Ana Souza"}]` {
		t.Fatalf("unexpected response: %s", response.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestListAssetsPaginatesWithLimitAndOffset(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	query := "SELECT id, id_plate, agency_id, unit_id, person_in_charge_id, description, acquisition_date, condition, is_active, created_at, updated_at FROM assets ORDER BY id ASC LIMIT $1 OFFSET $2"
	mock.ExpectQuery(regexp.QuoteMeta(query)).WithArgs(10, 20).
		WillReturnRows(sqlmock.NewRows([]string{"id", "id_plate", "agency_id", "unit_id", "person_in_charge_id", "description", "acquisition_date", "condition", "is_active", "created_at", "updated_at"}))

	response := httptest.NewRecorder()
	NewRouter(db).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/assets?limit=10&offset=20", nil))
	if response.Code != http.StatusOK || response.Body.String() != "[]" {
		t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestListAssetsRejectsInvalidPagination(t *testing.T) {
	gin.SetMode(gin.TestMode)
	response := httptest.NewRecorder()
	NewRouter(nil).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/assets?offset=-1", nil))
	if response.Code != http.StatusBadRequest || response.Body.String() != `{"error":"offset must be zero or greater"}` {
		t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
	}
}

func TestCreatePersonInChargeGeneratesAnID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	query := "INSERT INTO people_in_charge (id, name, email) VALUES ($1, $2, $3) RETURNING id, name, email"
	mock.ExpectQuery(regexp.QuoteMeta(query)).
		WithArgs(sqlmock.AnyArg(), "Ana Souza", "ana@example.com").
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "email"}).
			AddRow("9ac28a0f-92d2-4dcf-b20a-d6c78377b6dc", "Ana Souza", "ana@example.com"))

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/people-in-charge", strings.NewReader(`{"name":"Ana Souza","email":"ana@example.com"}`))
	request.Header.Set("Content-Type", "application/json")
	NewRouter(db).ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("unexpected status: %d %s", response.Code, response.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestHealth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	response := httptest.NewRecorder()
	NewRouter(nil).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health", nil))
	if response.Code != http.StatusOK || response.Body.String() != `{"status":"ok"}` {
		t.Fatalf("unexpected health response: %d %s", response.Code, response.Body.String())
	}
}

func TestCreateUUIDResourcesGeneratesAnID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, resource := range []struct {
		path  string
		table string
	}{
		{path: "/api/v1/agencies", table: "agencies"},
		{path: "/api/v1/units", table: "units"},
	} {
		t.Run(resource.table, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()

			query := "INSERT INTO " + resource.table + " (id, name) VALUES ($1, $2) RETURNING id, name"
			mock.ExpectQuery(regexp.QuoteMeta(query)).
				WithArgs(sqlmock.AnyArg(), "Headquarters").
				WillReturnRows(sqlmock.NewRows([]string{"id", "name"}).AddRow("8e05e774-c1bb-4668-92be-5d3ba85884ae", "Headquarters"))

			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, resource.path, strings.NewReader(`{"name":"Headquarters"}`))
			request.Header.Set("Content-Type", "application/json")
			NewRouter(db).ServeHTTP(response, request)

			if response.Code != http.StatusCreated {
				t.Fatalf("unexpected status: %d %s", response.Code, response.Body.String())
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestDocumentationEndpoints(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := NewRouter(nil)

	page := httptest.NewRecorder()
	router.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/docs", nil))
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "@scalar/api-reference") {
		t.Fatalf("unexpected Scalar page: %d %s", page.Code, page.Body.String())
	}

	spec := httptest.NewRecorder()
	router.ServeHTTP(spec, httptest.NewRequest(http.MethodGet, "/docs/openapi.yaml", nil))
	if spec.Code != http.StatusOK || !strings.Contains(spec.Body.String(), "openapi: 3.1.0") {
		t.Fatalf("unexpected OpenAPI document: %d %s", spec.Code, spec.Body.String())
	}
}
