package api

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type resource struct {
	table         string
	columns       []string
	generatesUUID bool
}

var (
	agencies       = resource{table: "agencies", columns: []string{"id", "name"}, generatesUUID: true}
	units          = resource{table: "units", columns: []string{"id", "name"}, generatesUUID: true}
	assets         = resource{table: "assets", columns: []string{"id", "id_plate", "agency_id", "unit_id", "person_in_charge_id", "description", "acquisition_date", "condition", "is_active", "created_at", "updated_at"}}
	peopleInCharge = resource{table: "people_in_charge", columns: []string{"id", "name", "email"}, generatesUUID: true}
)

// NewRouter registers the non-authenticated API routes under /api/v1.
func NewRouter(db *sql.DB) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	registerDocs(r)
	r.GET("/health", health)
	r.GET("/api/v1/health", health)

	v1 := r.Group("/api/v1")
	registerCRUD(v1, "/agencies", agencies, db, list(agencies, db))
	registerCRUD(v1, "/units", units, db, list(units, db))
	registerCRUD(v1, "/assets", assets, db, listAssets(db, true))
	v1.GET("/people-in-charge", list(peopleInCharge, db))
	v1.POST("/people-in-charge", create(peopleInCharge, db))

	v1.GET("/agencies/:id/assets", listAssets(db, false, "agency_id", "id"))
	v1.GET("/units/:id/assets", listAssets(db, false, "unit_id", "id"))
	v1.GET("/assets/inactive", listAssets(db, false, "is_active=false"))
	v1.GET("/assets/active", listAssets(db, false, "is_active=true"))

	// The current schema has no foreign keys joining these resources. Keeping the
	// routes explicit avoids returning an incorrect unfiltered collection.
	v1.GET("/agencies/:id/units", relationshipUnavailable)

	reports := v1.Group("/reports/assets")
	reports.GET("/summary", summary(db))
	reports.GET("/by-agency", grouped(db, "agency_id"))
	reports.GET("/by-condition", grouped(db, "condition"))
	reports.GET("/by-unit", grouped(db, "unit_id"))
	reports.GET("/by-person-in-charge", grouped(db, "person_in_charge_id"))
	reports.GET("/acquisitions", acquisitions(db))
	return r
}

func health(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) }

func relationshipUnavailable(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{"error": "relationship is not represented by the current database schema"})
}

func registerCRUD(group *gin.RouterGroup, path string, r resource, db *sql.DB, listHandler gin.HandlerFunc) {
	group.GET(path, listHandler)
	group.POST(path, create(r, db))
	group.GET(path+"/:id", get(r, db))
	group.PUT(path+"/:id", update(r, db))
	group.PATCH(path+"/:id", update(r, db))
	group.DELETE(path+"/:id", remove(r, db))
}

func list(r resource, db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.QueryContext(c, "SELECT "+strings.Join(r.columns, ", ")+" FROM "+r.table+" ORDER BY id")
		if err != nil {
			databaseError(c, err)
			return
		}
		defer rows.Close()
		result, err := readRows(rows)
		if err != nil {
			databaseError(c, err)
			return
		}
		c.JSON(http.StatusOK, result)
	}
}

func get(r resource, db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		row, err := queryOne(c, db, "SELECT "+strings.Join(r.columns, ", ")+" FROM "+r.table+" WHERE id = $1", c.Param("id"))
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "resource not found"})
			return
		}
		if err != nil {
			databaseError(c, err)
			return
		}
		c.JSON(http.StatusOK, row)
	}
}

func create(r resource, db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) { writeResource(c, db, r, false) }
}
func update(r resource, db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) { writeResource(c, db, r, true) }
}

func writeResource(c *gin.Context, db *sql.DB, r resource, isUpdate bool) {
	values, err := requestValues(c, r)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if len(values) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "request body has no writable fields"})
		return
	}

	fields, args := make([]string, 0, len(values)), make([]any, 0, len(values)+1)
	if !isUpdate && r.generatesUUID {
		id, err := newUUID()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not generate resource ID"})
			return
		}
		fields, args = append(fields, "id"), append(args, id)
	}
	for _, col := range r.columns[1:] {
		if value, ok := values[col]; ok {
			fields, args = append(fields, col), append(args, value)
		}
	}
	var query string
	if isUpdate {
		assignments := make([]string, len(fields))
		for i, field := range fields {
			assignments[i] = fmt.Sprintf("%s = $%d", field, i+1)
		}
		args = append(args, c.Param("id"))
		query = "UPDATE " + r.table + " SET " + strings.Join(assignments, ", ") + " WHERE id = $" + strconv.Itoa(len(args)) + " RETURNING " + strings.Join(r.columns, ", ")
	} else {
		placeholders := make([]string, len(fields))
		for i := range fields {
			placeholders[i] = "$" + strconv.Itoa(i+1)
		}
		query = "INSERT INTO " + r.table + " (" + strings.Join(fields, ", ") + ") VALUES (" + strings.Join(placeholders, ", ") + ") RETURNING " + strings.Join(r.columns, ", ")
	}
	row, err := queryOne(c, db, query, args...)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "resource not found"})
		return
	}
	if err != nil {
		databaseError(c, err)
		return
	}
	status := http.StatusOK
	if !isUpdate {
		status = http.StatusCreated
	}
	c.JSON(status, row)
}

func newUUID() (string, error) {
	value := make([]byte, 16)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	value[6] = value[6]&0x0f | 0x40
	value[8] = value[8]&0x3f | 0x80
	encoded := hex.EncodeToString(value)
	return encoded[0:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:32], nil
}

func remove(r resource, db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		result, err := db.ExecContext(c, "DELETE FROM "+r.table+" WHERE id = $1", c.Param("id"))
		if err != nil {
			databaseError(c, err)
			return
		}
		count, err := result.RowsAffected()
		if err != nil {
			databaseError(c, err)
			return
		}
		if count == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "resource not found"})
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func requestValues(c *gin.Context, r resource) (map[string]any, error) {
	var raw map[string]json.RawMessage
	if err := c.ShouldBindJSON(&raw); err != nil {
		return nil, fmt.Errorf("invalid JSON body")
	}
	allowed := make(map[string]bool, len(r.columns))
	for _, column := range r.columns[1:] {
		allowed[column] = true
	}
	values := make(map[string]any, len(raw))
	for key, data := range raw {
		if !allowed[key] {
			return nil, fmt.Errorf("field %q is not writable", key)
		}
		var value any
		if err := json.Unmarshal(data, &value); err != nil {
			return nil, fmt.Errorf("invalid field %q", key)
		}
		values[key] = value
	}
	return values, nil
}

func listAssets(db *sql.DB, offsetPagination bool, fixed ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		where, args := make([]string, 0, 6), make([]any, 0, 5)
		for index := 0; index < len(fixed); index++ {
			clause := fixed[index]
			if strings.Contains(clause, "=") {
				where = append(where, clause)
				continue
			}
			if index+1 >= len(fixed) {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid route configuration"})
				return
			}
			index++
			args, where = append(args, c.Param(fixed[index])), append(where, clause+" = $"+strconv.Itoa(len(args)))
		}
		filters := map[string]string{"agency_id": "agency_id", "unit_id": "unit_id", "person_in_charge_id": "person_in_charge_id", "condition": "condition"}
		for queryKey, column := range filters {
			if value := c.Query(queryKey); value != "" {
				args, where = append(args, value), append(where, column+" = $"+strconv.Itoa(len(args)))
			}
		}
		if value, exists := c.GetQuery("inactive"); exists {
			if value != "true" && value != "false" {
				c.JSON(400, gin.H{"error": "inactive must be true or false"})
				return
			}
			args, where = append(args, value == "false"), append(where, "is_active = $"+strconv.Itoa(len(args)))
		}
		query := "SELECT " + strings.Join(assets.columns, ", ") + " FROM assets"
		if len(where) > 0 {
			query += " WHERE " + strings.Join(where, " AND ")
		}
		query += " ORDER BY " + assetSort(c.Query("sort")) + " " + sortOrder(c.Query("order"))
		if offsetPagination {
			limit, offset, err := pagination(c)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			args = append(args, limit, offset)
			query += " LIMIT $" + strconv.Itoa(len(args)-1) + " OFFSET $" + strconv.Itoa(len(args))
		} else if page, limit, ok := legacyPagination(c); ok {
			args = append(args, limit, (page-1)*limit)
			query += " LIMIT $" + strconv.Itoa(len(args)-1) + " OFFSET $" + strconv.Itoa(len(args))
		}
		rows, err := db.QueryContext(c, query, args...)
		if err != nil {
			databaseError(c, err)
			return
		}
		defer rows.Close()
		result, err := readRows(rows)
		if err != nil {
			databaseError(c, err)
			return
		}
		c.JSON(http.StatusOK, result)
	}
}

func pagination(c *gin.Context) (int, int, error) {
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "100"))
	if err != nil || limit < 1 || limit > 100 {
		return 0, 0, fmt.Errorf("limit must be between 1 and 100")
	}
	offset, err := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if err != nil || offset < 0 {
		return 0, 0, fmt.Errorf("offset must be zero or greater")
	}
	return limit, offset, nil
}

func legacyPagination(c *gin.Context) (int, int, bool) {
	pageText, limitText := c.Query("page"), c.Query("limit")
	if pageText == "" && limitText == "" {
		return 0, 0, false
	}
	page, err1 := strconv.Atoi(pageText)
	limit, err2 := strconv.Atoi(limitText)
	if err1 != nil || err2 != nil || page < 1 || limit < 1 || limit > 100 {
		return 0, 0, false
	}
	return page, limit, true
}
func assetSort(value string) string {
	if column, ok := map[string]string{"id": "id", "placa": "id_plate", "nome": "description", "estado": "condition", "data_aquisicao": "acquisition_date"}[value]; ok {
		return column
	}
	return "id"
}
func sortOrder(value string) string {
	if strings.EqualFold(value, "desc") {
		return "DESC"
	}
	return "ASC"
}

func summary(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		row, err := queryOne(c, db, "SELECT COUNT(*) AS total, COUNT(*) FILTER (WHERE is_active) AS ativos, COUNT(*) FILTER (WHERE NOT is_active) AS baixados FROM assets")
		if err != nil {
			databaseError(c, err)
			return
		}
		c.JSON(200, row)
	}
}
func grouped(db *sql.DB, field string) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.QueryContext(c, "SELECT "+field+" AS chave, COUNT(*) AS total FROM assets GROUP BY "+field+" ORDER BY "+field)
		if err != nil {
			databaseError(c, err)
			return
		}
		defer rows.Close()
		result, err := readRows(rows)
		if err != nil {
			databaseError(c, err)
			return
		}
		c.JSON(200, result)
	}
}
func acquisitions(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.QueryContext(c, "SELECT acquisition_date AS data_aquisicao, COUNT(*) AS total FROM assets GROUP BY acquisition_date ORDER BY acquisition_date")
		if err != nil {
			databaseError(c, err)
			return
		}
		defer rows.Close()
		result, err := readRows(rows)
		if err != nil {
			databaseError(c, err)
			return
		}
		c.JSON(200, result)
	}
}

func queryOne(c *gin.Context, db *sql.DB, query string, args ...any) (gin.H, error) {
	rows, err := db.QueryContext(c, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	values, err := readRows(rows)
	if err != nil {
		return nil, err
	}
	if len(values) == 0 {
		return nil, sql.ErrNoRows
	}
	return values[0], nil
}
func readRows(rows *sql.Rows) ([]gin.H, error) {
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	result := make([]gin.H, 0)
	for rows.Next() {
		values := make([]any, len(columns))
		pointers := make([]any, len(columns))
		for i := range values {
			pointers[i] = &values[i]
		}
		if err := rows.Scan(pointers...); err != nil {
			return nil, err
		}
		item := gin.H{}
		for i, column := range columns {
			if bytes, ok := values[i].([]byte); ok {
				item[column] = string(bytes)
			} else {
				item[column] = values[i]
			}
		}
		result = append(result, item)
	}
	return result, rows.Err()
}
func databaseError(c *gin.Context, err error) {
	c.JSON(http.StatusInternalServerError, gin.H{"error": "database operation failed"})
}
