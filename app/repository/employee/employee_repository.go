package repoemployee

import (
	"database/sql"

	"gc1/app/model"
)

type Repository interface {
	GetAll() ([]model.Employee, error)
	GetByID(id int) (*model.Employee, error)
	Create(e *model.Employee) error
	Update(id int, e *model.Employee) (*model.Employee, error)
	Delete(id int) (bool, error)
}

type repository struct{ db *sql.DB }

func NewRepository(db *sql.DB) Repository { return &repository{db} }

func (r *repository) GetAll() ([]model.Employee, error) {
	rows, err := r.db.Query(`SELECT id,name,email,phone,created_at,updated_at FROM employees ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Employee
	for rows.Next() {
		var e model.Employee
		if err := rows.Scan(&e.ID, &e.Name, &e.Email, &e.Phone, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, rows.Err()
}

func (r *repository) GetByID(id int) (*model.Employee, error) {
	var e model.Employee
	err := r.db.QueryRow(`SELECT id,name,email,phone,created_at,updated_at FROM employees WHERE id=?`, id).
		Scan(&e.ID, &e.Name, &e.Email, &e.Phone, &e.CreatedAt, &e.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *repository) Create(e *model.Employee) error {
	return r.db.QueryRow(
		`INSERT INTO employees (name,email,phone) VALUES (?,?,?)
         RETURNING id, created_at, updated_at`,
		e.Name, e.Email, e.Phone,
	).Scan(&e.ID, &e.CreatedAt, &e.UpdatedAt)
}

func (r *repository) Update(id int, e *model.Employee) (*model.Employee, error) {
	_, err := r.db.Exec(
		`UPDATE employees SET name=?, email=?, phone=?, updated_at=NOW() WHERE id=?`,
		e.Name, e.Email, e.Phone, id,
	)
	if err != nil {
		return nil, err
	}
	return r.GetByID(id)
}

func (r *repository) Delete(id int) (bool, error) {
	res, err := r.db.Exec(`DELETE FROM employees WHERE id=?`, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}
