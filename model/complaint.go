package model

import (
	"myapp/dataStore/postgres"
)

type Complaint struct {
	ID                int64  `json:"id"`
	Title             string `json:"title"`
	Description       string `json:"description"`
	Category          string `json:"category"`
	Location          string `json:"location"`
	Priority          string `json:"priority"`
	Status            string `json:"status"`
	StudentID         int64  `json:"student_id"`
	StudentName       string `json:"student_name,omitempty"`
	StudentEmail      string `json:"student_email,omitempty"`
	StudentCode       string `json:"student_code,omitempty"`
	AssignedStaffID   int64  `json:"assigned_staff_id,omitempty"`
	AssignedStaffName string `json:"assigned_staff_name,omitempty"`
	AssignedDept      string `json:"assigned_dept,omitempty"`
	ResolutionNote    string `json:"resolution_note,omitempty"`
	Progress          int    `json:"progress"`
	Attachment        string `json:"attachment,omitempty"`
	CreatedAt         string `json:"created_at,omitempty"`
	UpdatedAt         string `json:"updated_at,omitempty"`
}

type ComplaintStats struct {
	Total      int `json:"total"`
	Open       int `json:"open"`
	InProgress int `json:"in_progress"`
	Resolved   int `json:"resolved"`
	Pending    int `json:"pending"`
}

const selectCols = `
	c.id, c.title, c.description, c.category, c.location,
	c.priority, c.status, c.student_id,
	u.fname||' '||u.lname AS student_name,
	u.email AS student_email,
	COALESCE(u.student_id,'') AS student_code,
	COALESCE(c.assigned_staff_id,0),
	COALESCE(s.fname||' '||s.lname,'') AS staff_name,
	COALESCE(s.department,'') AS staff_dept,
	COALESCE(c.resolution_note,''),
	COALESCE(c.progress,0),
	COALESCE(c.attachment,''),
	COALESCE(c.created_at::text,''),
	COALESCE(c.updated_at::text,'')`

const fromJoin = `
	FROM complaint c
	JOIN users u ON c.student_id = u.id
	LEFT JOIN users s ON c.assigned_staff_id = s.id`

func scanRow(rows interface{ Scan(...interface{}) error }) (Complaint, error) {
	var c Complaint
	err := rows.Scan(
		&c.ID, &c.Title, &c.Description, &c.Category, &c.Location,
		&c.Priority, &c.Status, &c.StudentID,
		&c.StudentName, &c.StudentEmail, &c.StudentCode,
		&c.AssignedStaffID, &c.AssignedStaffName, &c.AssignedDept,
		&c.ResolutionNote, &c.Progress, &c.Attachment,
		&c.CreatedAt, &c.UpdatedAt,
	)
	return c, err
}

func (c *Complaint) Create() error {
	if c.Priority == "" {
		c.Priority = "Medium"
	}
	return postgres.Db.QueryRow(`
		INSERT INTO complaint(title,description,category,location,priority,status,student_id,progress,attachment)
		VALUES($1,$2,$3,$4,$5,'Open',$6,0,$7) RETURNING id;`,
		c.Title, c.Description, c.Category, c.Location,
		c.Priority, c.StudentID, c.Attachment,
	).Scan(&c.ID)
}

func (c *Complaint) Read() error {
	row := postgres.Db.QueryRow(`SELECT `+selectCols+fromJoin+` WHERE c.id=$1;`, c.ID)
	result, err := scanRow(row)
	if err != nil {
		return err
	}
	*c = result
	return nil
}

func (c *Complaint) Update() error {
	return postgres.Db.QueryRow(`
		UPDATE complaint
		SET status=$1,
		    assigned_staff_id=NULLIF($2,0),
		    resolution_note=$3,
		    progress=$4,
		    updated_at=NOW()
		WHERE id=$5 RETURNING id;`,
		c.Status, c.AssignedStaffID, c.ResolutionNote, c.Progress, c.ID,
	).Scan(&c.ID)
}

func (c *Complaint) Delete() error {
	return postgres.Db.QueryRow(
		`DELETE FROM complaint WHERE id=$1 RETURNING id;`, c.ID,
	).Scan(&c.ID)
}

func GetAllComplaints(status, category string) ([]Complaint, error) {
	query := `SELECT ` + selectCols + fromJoin
	var args []interface{}
	if status != "" && category != "" {
		query += ` WHERE c.status=$1 AND c.category=$2`
		args = []interface{}{status, category}
	} else if status != "" {
		query += ` WHERE c.status=$1`
		args = []interface{}{status}
	} else if category != "" {
		query += ` WHERE c.category=$1`
		args = []interface{}{category}
	}
	query += ` ORDER BY c.created_at DESC;`
	rows, err := postgres.Db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Complaint
	for rows.Next() {
		c, err := scanRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, nil
}

func GetComplaintsByStudent(studentUserID int64) ([]Complaint, error) {
	rows, err := postgres.Db.Query(
		`SELECT `+selectCols+fromJoin+` WHERE c.student_id=$1 ORDER BY c.created_at DESC;`,
		studentUserID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Complaint
	for rows.Next() {
		c, err := scanRow(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, nil
}

func GetStatsByStudent(studentUserID int64) (ComplaintStats, error) {
	var s ComplaintStats
	err := postgres.Db.QueryRow(`
		SELECT COUNT(*),
		  COUNT(*) FILTER (WHERE status='Open'),
		  COUNT(*) FILTER (WHERE status='In Progress'),
		  COUNT(*) FILTER (WHERE status='Resolved'),
		  COUNT(*) FILTER (WHERE status='Pending')
		FROM complaint WHERE student_id=$1;`, studentUserID,
	).Scan(&s.Total, &s.Open, &s.InProgress, &s.Resolved, &s.Pending)
	return s, err
}

func GetStatsAll() (ComplaintStats, error) {
	var s ComplaintStats
	err := postgres.Db.QueryRow(`
		SELECT COUNT(*),
		  COUNT(*) FILTER (WHERE status='Open'),
		  COUNT(*) FILTER (WHERE status='In Progress'),
		  COUNT(*) FILTER (WHERE status='Resolved'),
		  COUNT(*) FILTER (WHERE status='Pending')
		FROM complaint;`,
	).Scan(&s.Total, &s.Open, &s.InProgress, &s.Resolved, &s.Pending)
	return s, err
}
