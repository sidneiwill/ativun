package assets

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
)

func TestListReturnsAssets(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	createdAt := time.Date(2026, time.August, 16, 0, 0, 0, 0, time.UTC)
	mock.ExpectQuery(regexp.QuoteMeta(listQuery)).WillReturnRows(
		sqlmock.NewRows([]string{
			"id", "id_plate", "agency_id", "unit_id", "person_in_charge_id",
			"description", "acquisition_date", "condition", "is_active",
			"created_at", "updated_at",
		}).AddRow(
			int64(1), "PAT-001", "agency-id", "unit-id", "person-id",
			"Notebook", nil, "good", true, createdAt, createdAt,
		),
	)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/assets", List(db))

	request := httptest.NewRequest(http.MethodGet, "/assets", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}

	expected := `[{"id":1,"idPlate":"PAT-001","agencyId":"agency-id","unitId":"unit-id","personInChargeId":"person-id","description":"Notebook","acquisitionDate":null,"condition":"good","isActive":true,"createdAt":"2026-08-16T00:00:00Z","updatedAt":"2026-08-16T00:00:00Z"}]`
	if response.Body.String() != expected {
		t.Fatalf("unexpected body: %s", response.Body.String())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
