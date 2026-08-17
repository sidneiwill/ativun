package assets

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const listQuery = `
SELECT
    id, id_plate, agency_id, unit_id, person_in_charge_id,
    description, acquisition_date, condition, is_active,
    created_at, updated_at
FROM assets
ORDER BY id`

type Asset struct {
	ID               int64      `json:"id"`
	IDPlate          string     `json:"idPlate"`
	AgencyID         string     `json:"agencyId"`
	UnitID           string     `json:"unitId"`
	PersonInChargeID string     `json:"personInChargeId"`
	Description      string     `json:"description"`
	AcquisitionDate  *time.Time `json:"acquisitionDate"`
	Condition        string     `json:"condition"`
	IsActive         bool       `json:"isActive"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
}

// List returns all assets ordered by their identifier.
func List(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.QueryContext(c.Request.Context(), listQuery)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list assets"})
			return
		}
		defer rows.Close()

		assets := make([]Asset, 0)
		for rows.Next() {
			var asset Asset
			if err := rows.Scan(
				&asset.ID,
				&asset.IDPlate,
				&asset.AgencyID,
				&asset.UnitID,
				&asset.PersonInChargeID,
				&asset.Description,
				&asset.AcquisitionDate,
				&asset.Condition,
				&asset.IsActive,
				&asset.CreatedAt,
				&asset.UpdatedAt,
			); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "could not read asset"})
				return
			}

			assets = append(assets, asset)
		}

		if err := rows.Err(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list assets"})
			return
		}

		c.JSON(http.StatusOK, assets)
	}
}
