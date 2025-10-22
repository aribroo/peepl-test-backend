package repository

import (
	"database/sql"
	"time"

	"github.com/aribroo/test-backend/models"
)

func CreateClient(db *sql.DB, c *models.ClientRequest) (int, error) {
	query := `
		INSERT INTO my_client (name, slug, is_project, self_capture, client_prefix, client_logo, address, phone_number, city, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		RETURNING id
	`
	isProject := "0"
	if c.IsProject != nil {
		isProject = *c.IsProject
	}
	selfCapture := "1"
	if c.SelfCapture != nil {
		selfCapture = *c.SelfCapture
	}
	clientLogo := "no-image.jpg"
	if c.ClientLogo != nil {
		clientLogo = *c.ClientLogo
	}

	var id int
	now := time.Now()
	err := db.QueryRow(query, c.Name, c.Slug, isProject, selfCapture, c.ClientPrefix, clientLogo, c.Address, c.PhoneNumber, c.City, now, now).Scan(&id)
	return id, err
}

func GetAllClients(db *sql.DB) ([]models.Client, error) {
	query := `
		SELECT id, name, slug, is_project, self_capture, client_prefix, client_logo, address, phone_number, city, created_at, updated_at, deleted_at
		FROM my_client
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC
	`
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clients []models.Client
	for rows.Next() {
		var client models.Client
		err := rows.Scan(
			&client.ID,
			&client.Name,
			&client.Slug,
			&client.IsProject,
			&client.SelfCapture,
			&client.ClientPrefix,
			&client.ClientLogo,
			&client.Address,
			&client.PhoneNumber,
			&client.City,
			&client.CreatedAt,
			&client.UpdatedAt,
			&client.DeletedAt,
		)
		if err != nil {
			continue
		}
		clients = append(clients, client)
	}

	return clients, nil
}

func GetClientByID(db *sql.DB, id interface{}) (*models.Client, error) {
	query := `SELECT id, name, slug, is_project, self_capture, client_prefix, client_logo, address, phone_number, city, created_at, updated_at, deleted_at
	FROM my_client WHERE id=$1 AND deleted_at IS NULL`
	var client models.Client
	err := db.QueryRow(query, id).Scan(&client.ID, &client.Name, &client.Slug, &client.IsProject, &client.SelfCapture, &client.ClientPrefix, &client.ClientLogo, &client.Address, &client.PhoneNumber, &client.City, &client.CreatedAt, &client.UpdatedAt, &client.DeletedAt)
	if err != nil {
		return nil, err
	}
	return &client, nil
}

func UpdateClient(db *sql.DB, id string, req *models.ClientRequest) error {
	isProject := "0"
	if req.IsProject != nil {
		isProject = *req.IsProject
	}
	selfCapture := "1"
	if req.SelfCapture != nil {
		selfCapture = *req.SelfCapture
	}
	clientLogo := "no-image.jpg"
	if req.ClientLogo != nil {
		clientLogo = *req.ClientLogo
	}

	query := `
		UPDATE my_client
		SET name=$1, slug=$2, is_project=$3, self_capture=$4, client_prefix=$5, client_logo=$6,
		    address=$7, phone_number=$8, city=$9, updated_at=$10
		WHERE id=$11 AND deleted_at IS NULL
	`
	_, err := db.Exec(query, req.Name, req.Slug, isProject, selfCapture, req.ClientPrefix,
		clientLogo, req.Address, req.PhoneNumber, req.City, time.Now(), id)
	return err
}

func DeleteClient(db *sql.DB, id string) error {
	query := `
		UPDATE my_client
		SET deleted_at = $1
		WHERE id = $2 AND deleted_at IS NULL
	`
	_, err := db.Exec(query, time.Now(), id)
	return err
}
