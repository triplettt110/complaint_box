package model

import (
	"myapp/dataStore/postgres"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID         int64  `json:"id"`
	FirstName  string `json:"fname"`
	LastName   string `json:"lname"`
	Email      string `json:"email"`
	Password   string `json:"password,omitempty"`
	Role       string `json:"role"`
	StudentID  string `json:"student_id,omitempty"`
	Department string `json:"department,omitempty"`
	Phone      string `json:"phone,omitempty"`
	Bio        string `json:"bio,omitempty"`
	ProfilePic string `json:"profile_pic,omitempty"`
	CreatedAt  string `json:"created_at,omitempty"`
	UpdatedAt  string `json:"updated_at,omitempty"`
}

const (
	queryInsertUser = `
		INSERT INTO users(fname, lname, email, password, role, student_id, department)
		VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING id;`

	queryGetByEmail = `
		SELECT id, fname, lname, email, password, role,
		       COALESCE(student_id,''), COALESCE(department,''),
		       COALESCE(phone,''), COALESCE(bio,''), COALESCE(profile_pic,''),
		       COALESCE(created_at::text,''), COALESCE(updated_at::text,'')
		FROM users WHERE email=$1;`

	queryGetByID = `
		SELECT id, fname, lname, email, role,
		       COALESCE(student_id,''), COALESCE(department,''),
		       COALESCE(phone,''), COALESCE(bio,''), COALESCE(profile_pic,''),
		       COALESCE(created_at::text,''), COALESCE(updated_at::text,'')
		FROM users WHERE id=$1;`

	queryUpdateProfile = `
		UPDATE users
		SET fname=$1, lname=$2, phone=$3, bio=$4, student_id=$5, department=$6, updated_at=NOW()
		WHERE id=$7 RETURNING id;`

	queryUpdateProfilePic = `
		UPDATE users SET profile_pic=$1, updated_at=NOW()
		WHERE id=$2 RETURNING id;`

	queryGetAllStaff = `
		SELECT id, fname, lname, email, role,
		       COALESCE(student_id,''), COALESCE(department,''),
		       COALESCE(phone,''), COALESCE(bio,''), COALESCE(profile_pic,''),
		       COALESCE(created_at::text,''), COALESCE(updated_at::text,'')
		FROM users WHERE role='staff' ORDER BY fname;`
)

func (u *User) Create() error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return postgres.Db.QueryRow(queryInsertUser,
		u.FirstName, u.LastName, u.Email, string(hashed),
		u.Role, u.StudentID, u.Department,
	).Scan(&u.ID)
}

func (u *User) GetByEmail() error {
	return postgres.Db.QueryRow(queryGetByEmail, u.Email).Scan(
		&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.Password, &u.Role,
		&u.StudentID, &u.Department, &u.Phone, &u.Bio, &u.ProfilePic,
		&u.CreatedAt, &u.UpdatedAt,
	)
}

func (u *User) GetByID() error {
	return postgres.Db.QueryRow(queryGetByID, u.ID).Scan(
		&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.Role,
		&u.StudentID, &u.Department, &u.Phone, &u.Bio, &u.ProfilePic,
		&u.CreatedAt, &u.UpdatedAt,
	)
}

func (u *User) UpdateProfile() error {
	return postgres.Db.QueryRow(queryUpdateProfile,
		u.FirstName, u.LastName, u.Phone, u.Bio,
		u.StudentID, u.Department, u.ID,
	).Scan(&u.ID)
}

func (u *User) UpdateProfilePic(base64Img string) error {
	return postgres.Db.QueryRow(queryUpdateProfilePic, base64Img, u.ID).Scan(&u.ID)
}

func (u *User) CheckPassword(plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(plain)) == nil
}

func GetAllStaff() ([]User, error) {
	rows, err := postgres.Db.Query(queryGetAllStaff)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var staff []User
	for rows.Next() {
		var u User
		if err := rows.Scan(
			&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.Role,
			&u.StudentID, &u.Department, &u.Phone, &u.Bio, &u.ProfilePic,
			&u.CreatedAt, &u.UpdatedAt,
		); err != nil {
			return nil, err
		}
		staff = append(staff, u)
	}
	return staff, nil
}
