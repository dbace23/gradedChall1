package serviceemployee

import (
	"errors"
	"strings"

	"gc1/app/model"
	repoemployee "gc1/app/repository/employee"
)

type Service interface {
	GetAll() ([]model.Employee, error)
	GetByID(id int) (*model.Employee, error)
	Create(e *model.Employee) error
	Update(id int, e *model.Employee) (*model.Employee, error)
	Delete(id int) (bool, error)
}

type service struct{ repo repoemployee.Repository }

func NewService(r repoemployee.Repository) Service { return &service{r} }

func (s *service) GetAll() ([]model.Employee, error)       { return s.repo.GetAll() }
func (s *service) GetByID(id int) (*model.Employee, error) { return s.repo.GetByID(id) }
func (s *service) Delete(id int) (bool, error)             { return s.repo.Delete(id) }

func (s *service) Create(e *model.Employee) error {
	if err := validate(e); err != nil {
		return err
	}
	return s.repo.Create(e)
}

func (s *service) Update(id int, e *model.Employee) (*model.Employee, error) {
	if err := validate(e); err != nil {
		return nil, err
	}
	return s.repo.Update(id, e)
}

func validate(e *model.Employee) error {
	if strings.TrimSpace(e.Name) == "" || strings.TrimSpace(e.Email) == "" || strings.TrimSpace(e.Phone) == "" {
		return errors.New("name, email, and phone are required")
	}
	return nil
}
