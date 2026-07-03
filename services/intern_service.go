package services

import (
	"intern-management-system/models"
	"intern-management-system/repositories"
)

func CreateIntern(intern models.Intern) error {

	return repositories.CreateIntern(intern)

}
func GetInterns() ([]models.Intern, error) {

	return repositories.GetInterns()

}
func UpdateIntern(id string, intern models.Intern) error {

	return repositories.UpdateIntern(id, intern)

}
func DeleteIntern(id string) error {

	return repositories.DeleteIntern(id)

}
