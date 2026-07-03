package repositories

import (
	"intern-management-system/config"
	"intern-management-system/models"
)

func CreateIntern(intern models.Intern) error {

	query := `
	INSERT INTO interns(name, email, department, status)
	VALUES($1, $2, $3, $4)
	`

	_, err := config.DB.Exec(
		query,
		intern.Name,
		intern.Email,
		intern.Department,
		intern.Status,
	)

	return err
}
func GetInterns() ([]models.Intern, error) {

	rows, err := config.DB.Query(`
		SELECT id, name, email, department, status
		FROM interns
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var interns []models.Intern

	for rows.Next() {

		var intern models.Intern

		err := rows.Scan(
			&intern.ID,
			&intern.Name,
			&intern.Email,
			&intern.Department,
			&intern.Status,
		)

		if err != nil {
			return nil, err
		}

		interns = append(interns, intern)
	}

	return interns, nil
}
func UpdateIntern(id string, intern models.Intern) error {

	query := `
	UPDATE interns
	SET name=$1,
	    email=$2,
	    department=$3,
	    status=$4
	WHERE id=$5
	`

	_, err := config.DB.Exec(
		query,
		intern.Name,
		intern.Email,
		intern.Department,
		intern.Status,
		id,
	)

	return err
}
func DeleteIntern(id string) error {

	query := "DELETE FROM interns WHERE id=$1"

	_, err := config.DB.Exec(query, id)

	return err
}
