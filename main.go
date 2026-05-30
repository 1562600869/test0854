package main

import (
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	_ "github.com/mattn/go-sqlite3"
)

type Student struct {
	ID          int64  `json:"id"`
	Nickname    string `json:"nickname"`
	Weight      int    `json:"weight"`
	WeightClass string `json:"weight_class"`
	Age         int    `json:"age"`
	CreatedAt   string `json:"created_at"`
}

type Training struct {
	ID           int64  `json:"id"`
	StudentID    int64  `json:"student_id"`
	StudentName  string `json:"student_name"`
	Date         string `json:"date"`
	Type         string `json:"type"`
	Duration     int    `json:"duration"`
	CoachComment string `json:"coach_comment"`
}

type WeightRecord struct {
	ID          int64  `json:"id"`
	StudentID   int64  `json:"student_id"`
	StudentName string `json:"student_name"`
	Weight      int    `json:"weight"`
	Date        string `json:"date"`
}

type TrainingStats struct {
	Type     string `json:"type"`
	Duration int    `json:"duration"`
	Count    int    `json:"count"`
}

var db *sql.DB

var trainingTypes = []string{"体能", "技术", "对练", "沙包"}

var weightClassFocus = map[string]string{
	"蝇量级": "速度与灵活性",
	"羽量级": "速度与爆发力",
	"轻量级": "技术与耐力",
	"中量级": "力量与战术",
	"重量级": "力量与防守",
}

var weightClasses = []string{"蝇量级", "羽量级", "轻量级", "中量级", "重量级"}

func isValidWeightClass(wc string) bool {
	for _, c := range weightClasses {
		if c == wc {
			return true
		}
	}
	return false
}

func isValidTrainingType(t string) bool {
	for _, typ := range trainingTypes {
		if typ == t {
			return true
		}
	}
	return false
}

func isValidWeightRange(w int) bool {
	return w >= 30 && w <= 150
}

func calcWeightClass(weight int) string {
	switch {
	case weight <= 52:
		return "蝇量级"
	case weight <= 57:
		return "羽量级"
	case weight <= 64:
		return "轻量级"
	case weight <= 75:
		return "中量级"
	default:
		return "重量级"
	}
}

func initDB(path string) error {
	var err error
	db, err = sql.Open("sqlite3", path+"?_journal_mode=WAL&_foreign_keys=1")
	if err != nil {
		return err
	}
	if err = db.Ping(); err != nil {
		return err
	}
	return createTables()
}

func createTables() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS students (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			nickname TEXT NOT NULL,
			weight INTEGER NOT NULL,
			weight_class TEXT NOT NULL,
			age INTEGER NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS trainings (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			student_id INTEGER NOT NULL,
			date TEXT NOT NULL,
			type TEXT NOT NULL CHECK(type IN ('体能', '技术', '对练', '沙包')),
			duration INTEGER NOT NULL,
			coach_comment TEXT DEFAULT '',
			FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS weight_records (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			student_id INTEGER NOT NULL,
			weight INTEGER NOT NULL,
			date TEXT NOT NULL,
			FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_trainings_student ON trainings(student_id)`,
		`CREATE INDEX IF NOT EXISTS idx_trainings_date ON trainings(date)`,
		`CREATE INDEX IF NOT EXISTS idx_weight_records_student ON weight_records(student_id)`,
		`CREATE INDEX IF NOT EXISTS idx_weight_records_date ON weight_records(date)`,
		`CREATE INDEX IF NOT EXISTS idx_students_weight_class ON students(weight_class)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return err
		}
	}
	return nil
}

func seedIfEmpty() error {
	var count int
	db.QueryRow("SELECT COUNT(*) FROM students").Scan(&count)
	if count > 0 {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	students := []Student{
		{Nickname: "铁拳小李", Weight: 50, Age: 22},
		{Nickname: "闪电阿杰", Weight: 55, Age: 28},
		{Nickname: "战狼老王", Weight: 62, Age: 30},
		{Nickname: "猛虎大张", Weight: 70, Age: 26},
		{Nickname: "暴风阿强", Weight: 82, Age: 35},
	}

	ids := make([]int64, len(students))
	for i, s := range students {
		wc := calcWeightClass(s.Weight)
		res, err := tx.Exec("INSERT INTO students (nickname, weight, weight_class, age) VALUES (?, ?, ?, ?)",
			s.Nickname, s.Weight, wc, s.Age)
		if err != nil {
			tx.Rollback()
			return err
		}
		ids[i], _ = res.LastInsertId()
	}

	trainings := []Training{
		{StudentID: ids[0], Date: "2026-05-28", Type: "体能", Duration: 45, CoachComment: "步伐灵活，继续保持"},
		{StudentID: ids[0], Date: "2026-05-29", Type: "技术", Duration: 60, CoachComment: "组合拳进步明显"},
		{StudentID: ids[1], Date: "2026-05-28", Type: "对练", Duration: 30, CoachComment: "反应速度需加强"},
		{StudentID: ids[1], Date: "2026-05-30", Type: "沙包", Duration: 40, CoachComment: "出拳力量有提升"},
		{StudentID: ids[2], Date: "2026-05-29", Type: "技术", Duration: 50, CoachComment: "防守姿势标准"},
		{StudentID: ids[2], Date: "2026-05-30", Type: "体能", Duration: 35, CoachComment: "耐力需要提高"},
		{StudentID: ids[3], Date: "2026-05-30", Type: "对练", Duration: 45, CoachComment: "力量优势明显，注意控制节奏"},
		{StudentID: ids[4], Date: "2026-05-28", Type: "沙包", Duration: 50, CoachComment: "重拳杀伤力大"},
		{StudentID: ids[4], Date: "2026-05-30", Type: "体能", Duration: 30, CoachComment: "体能需要加强"},
	}
	for _, t := range trainings {
		_, err := tx.Exec("INSERT INTO trainings (student_id, date, type, duration, coach_comment) VALUES (?, ?, ?, ?, ?)",
			t.StudentID, t.Date, t.Type, t.Duration, t.CoachComment)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	weights := []WeightRecord{
		{StudentID: ids[0], Weight: 52, Date: "2026-04-01"},
		{StudentID: ids[0], Weight: 51, Date: "2026-04-15"},
		{StudentID: ids[0], Weight: 50, Date: "2026-05-01"},
		{StudentID: ids[0], Weight: 50, Date: "2026-05-20"},
		{StudentID: ids[1], Weight: 57, Date: "2026-04-01"},
		{StudentID: ids[1], Weight: 56, Date: "2026-04-15"},
		{StudentID: ids[1], Weight: 55, Date: "2026-05-01"},
		{StudentID: ids[1], Weight: 55, Date: "2026-05-20"},
		{StudentID: ids[2], Weight: 65, Date: "2026-04-01"},
		{StudentID: ids[2], Weight: 63, Date: "2026-04-15"},
		{StudentID: ids[2], Weight: 62, Date: "2026-05-01"},
		{StudentID: ids[3], Weight: 72, Date: "2026-04-01"},
		{StudentID: ids[3], Weight: 71, Date: "2026-05-01"},
		{StudentID: ids[3], Weight: 70, Date: "2026-05-20"},
		{StudentID: ids[4], Weight: 85, Date: "2026-04-01"},
		{StudentID: ids[4], Weight: 83, Date: "2026-05-01"},
		{StudentID: ids[4], Weight: 82, Date: "2026-05-20"},
	}
	for _, w := range weights {
		_, err := tx.Exec("INSERT INTO weight_records (student_id, weight, date) VALUES (?, ?, ?)",
			w.StudentID, w.Weight, w.Date)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func closeDB() {
	if db != nil {
		db.Close()
	}
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func handleGetStudents(w http.ResponseWriter, r *http.Request) {
	wc := r.URL.Query().Get("weight_class")

	query := "SELECT id, nickname, weight, weight_class, age, created_at FROM students"
	args := []interface{}{}
	if wc != "" {
		query += " WHERE weight_class = ?"
		args = append(args, wc)
	}
	query += " ORDER BY id DESC"

	rows, err := db.Query(query, args...)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	defer rows.Close()

	students := []Student{}
	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.ID, &s.Nickname, &s.Weight, &s.WeightClass, &s.Age, &s.CreatedAt); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		students = append(students, s)
	}
	writeJSON(w, 200, students)
}

func handleCreateStudent(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Nickname string `json:"nickname"`
		Weight   int    `json:"weight"`
		Age      int    `json:"age"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, 400, "无效请求数据")
		return
	}
	if input.Nickname == "" || input.Weight <= 0 || input.Age <= 0 {
		writeError(w, 400, "昵称、体重、年龄不能为空")
		return
	}
	if !isValidWeightRange(input.Weight) {
		writeError(w, 400, "体重必须在30-150kg之间")
		return
	}

	wc := calcWeightClass(input.Weight)
	res, err := db.Exec("INSERT INTO students (nickname, weight, weight_class, age) VALUES (?, ?, ?, ?)",
		input.Nickname, input.Weight, wc, input.Age)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	id, _ := res.LastInsertId()

	var s Student
	db.QueryRow("SELECT id, nickname, weight, weight_class, age, created_at FROM students WHERE id = ?", id).
		Scan(&s.ID, &s.Nickname, &s.Weight, &s.WeightClass, &s.Age, &s.CreatedAt)
	writeJSON(w, 201, s)
}

func handleUpdateStudent(w http.ResponseWriter, r *http.Request, id int64) {
	var input struct {
		Nickname string `json:"nickname"`
		Weight   int    `json:"weight"`
		Age      int    `json:"age"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, 400, "无效请求数据")
		return
	}
	if input.Nickname == "" || input.Weight <= 0 || input.Age <= 0 {
		writeError(w, 400, "昵称、体重、年龄不能为空")
		return
	}
	if !isValidWeightRange(input.Weight) {
		writeError(w, 400, "体重必须在30-150kg之间")
		return
	}

	wc := calcWeightClass(input.Weight)
	_, err := db.Exec("UPDATE students SET nickname=?, weight=?, weight_class=?, age=? WHERE id=?",
		input.Nickname, input.Weight, wc, input.Age, id)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}

	var s Student
	db.QueryRow("SELECT id, nickname, weight, weight_class, age, created_at FROM students WHERE id = ?", id).
		Scan(&s.ID, &s.Nickname, &s.Weight, &s.WeightClass, &s.Age, &s.CreatedAt)
	writeJSON(w, 200, s)
}

func handleDeleteStudent(w http.ResponseWriter, id int64) {
	_, err := db.Exec("DELETE FROM students WHERE id = ?", id)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"status": "deleted"})
}

func handleGetTrainings(w http.ResponseWriter, r *http.Request) {
	month := r.URL.Query().Get("month")

	query := `SELECT t.id, t.student_id, s.nickname, t.date, t.type, t.duration, t.coach_comment
		FROM trainings t JOIN students s ON t.student_id = s.id`
	args := []interface{}{}
	if month != "" {
		query += " WHERE t.date LIKE ?"
		args = append(args, month+"%")
	}
	query += " ORDER BY t.date DESC, t.id DESC"

	rows, err := db.Query(query, args...)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	defer rows.Close()

	trainings := []Training{}
	for rows.Next() {
		var t Training
		if err := rows.Scan(&t.ID, &t.StudentID, &t.StudentName, &t.Date, &t.Type, &t.Duration, &t.CoachComment); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		trainings = append(trainings, t)
	}
	writeJSON(w, 200, trainings)
}

func handleCreateTraining(w http.ResponseWriter, r *http.Request) {
	var input struct {
		StudentID    int64  `json:"student_id"`
		Date         string `json:"date"`
		Type         string `json:"type"`
		Duration     int    `json:"duration"`
		CoachComment string `json:"coach_comment"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, 400, "无效请求数据")
		return
	}

	validType := isValidTrainingType(input.Type)
	if input.StudentID <= 0 {
		writeError(w, 400, "请选择学员")
		return
	}
	if input.Date == "" {
		writeError(w, 400, "请选择日期")
		return
	}
	if !validType {
		writeError(w, 400, "训练类型必须是：体能、技术、对练、沙包")
		return
	}
	if input.Duration <= 0 {
		writeError(w, 400, "训练时长必须是正整数")
		return
	}

	res, err := db.Exec("INSERT INTO trainings (student_id, date, type, duration, coach_comment) VALUES (?, ?, ?, ?, ?)",
		input.StudentID, input.Date, input.Type, input.Duration, input.CoachComment)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	id, _ := res.LastInsertId()

	var t Training
	db.QueryRow(`SELECT t.id, t.student_id, s.nickname, t.date, t.type, t.duration, t.coach_comment
		FROM trainings t JOIN students s ON t.student_id = s.id WHERE t.id = ?`, id).
		Scan(&t.ID, &t.StudentID, &t.StudentName, &t.Date, &t.Type, &t.Duration, &t.CoachComment)
	writeJSON(w, 201, t)
}

func handleDeleteTraining(w http.ResponseWriter, id int64) {
	_, err := db.Exec("DELETE FROM trainings WHERE id = ?", id)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"status": "deleted"})
}

func handleTrainingStats(w http.ResponseWriter, r *http.Request) {
	month := r.URL.Query().Get("month")
	if month == "" {
		writeError(w, 400, "请提供month参数(YYYY-MM)")
		return
	}

	rows, err := db.Query(`SELECT type, SUM(duration) as total_duration, COUNT(*) as count
		FROM trainings WHERE date LIKE ? GROUP BY type`, month+"%")
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	defer rows.Close()

	stats := []TrainingStats{}
	for rows.Next() {
		var s TrainingStats
		if err := rows.Scan(&s.Type, &s.Duration, &s.Count); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		stats = append(stats, s)
	}
	writeJSON(w, 200, stats)
}

func handleGetWeights(w http.ResponseWriter, r *http.Request) {
	sid := r.URL.Query().Get("student_id")

	query := `SELECT w.id, w.student_id, s.nickname, w.weight, w.date
		FROM weight_records w JOIN students s ON w.student_id = s.id`
	args := []interface{}{}
	if sid != "" {
		query += " WHERE w.student_id = ?"
		args = append(args, sid)
	}
	query += " ORDER BY w.date ASC"

	rows, err := db.Query(query, args...)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	defer rows.Close()

	records := []WeightRecord{}
	for rows.Next() {
		var wr WeightRecord
		if err := rows.Scan(&wr.ID, &wr.StudentID, &wr.StudentName, &wr.Weight, &wr.Date); err != nil {
			writeError(w, 500, err.Error())
			return
		}
		records = append(records, wr)
	}
	writeJSON(w, 200, records)
}

func handleCreateWeight(w http.ResponseWriter, r *http.Request) {
	var input struct {
		StudentID int64  `json:"student_id"`
		Weight    int    `json:"weight"`
		Date      string `json:"date"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, 400, "无效请求数据")
		return
	}
	if input.StudentID <= 0 || input.Weight <= 0 || input.Date == "" {
		writeError(w, 400, "学员、体重、日期不能为空")
		return
	}
	if !isValidWeightRange(input.Weight) {
		writeError(w, 400, "体重必须在30-150kg之间")
		return
	}

	res, err := db.Exec("INSERT INTO weight_records (student_id, weight, date) VALUES (?, ?, ?)",
		input.StudentID, input.Weight, input.Date)
	if err != nil {
		writeError(w, 500, err.Error())
		return
	}
	id, _ := res.LastInsertId()

	wc := calcWeightClass(input.Weight)
	db.Exec("UPDATE students SET weight=?, weight_class=? WHERE id=?", input.Weight, wc, input.StudentID)

	var wr WeightRecord
	db.QueryRow(`SELECT wr.id, wr.student_id, s.nickname, wr.weight, wr.date
		FROM weight_records wr JOIN students s ON wr.student_id = s.id WHERE wr.id = ?`, id).
		Scan(&wr.ID, &wr.StudentID, &wr.StudentName, &wr.Weight, &wr.Date)
	writeJSON(w, 201, wr)
}

func studentsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handleGetStudents(w, r)
	case http.MethodPost:
		handleCreateStudent(w, r)
	default:
		writeError(w, 405, "方法不允许")
	}
}

func studentHandler(w http.ResponseWriter, r *http.Request, id int64) {
	switch r.Method {
	case http.MethodPut:
		handleUpdateStudent(w, r, id)
	case http.MethodDelete:
		handleDeleteStudent(w, id)
	default:
		writeError(w, 405, "方法不允许")
	}
}

func trainingsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handleGetTrainings(w, r)
	case http.MethodPost:
		handleCreateTraining(w, r)
	default:
		writeError(w, 405, "方法不允许")
	}
}

func trainingHandler(w http.ResponseWriter, r *http.Request, id int64) {
	switch r.Method {
	case http.MethodDelete:
		handleDeleteTraining(w, id)
	default:
		writeError(w, 405, "方法不允许")
	}
}

func trainingStatsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, "方法不允许")
		return
	}
	handleTrainingStats(w, r)
}

func weightsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handleGetWeights(w, r)
	case http.MethodPost:
		handleCreateWeight(w, r)
	default:
		writeError(w, 405, "方法不允许")
	}
}

func apiRouter(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api")

	if strings.HasPrefix(path, "/students") && path != "/students" {
		parts := strings.TrimPrefix(path, "/students/")
		id, err := strconv.ParseInt(parts, 10, 64)
		if err != nil {
			writeError(w, 400, "无效ID")
			return
		}
		studentHandler(w, r, id)
		return
	}

	if strings.HasPrefix(path, "/trainings/stats") {
		trainingStatsHandler(w, r)
		return
	}

	if strings.HasPrefix(path, "/trainings") && path != "/trainings" {
		parts := strings.TrimPrefix(path, "/trainings/")
		id, err := strconv.ParseInt(parts, 10, 64)
		if err != nil {
			writeError(w, 400, "无效ID")
			return
		}
		trainingHandler(w, r, id)
		return
	}

	switch path {
	case "/students":
		studentsHandler(w, r)
	case "/trainings":
		trainingsHandler(w, r)
	case "/weights":
		weightsHandler(w, r)
	default:
		writeError(w, 404, fmt.Sprintf("未找到路由: %s", path))
	}
}

func main() {
	port := flag.Int("port", 6600, "服务端口")
	flag.Parse()

	dbPath := "boxing.db"
	if err := initDB(dbPath); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer closeDB()

	if err := seedIfEmpty(); err != nil {
		log.Printf("种子数据插入失败: %v", err)
	}

	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/", fs)

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		apiRouter(w, r)
	})

	addr := fmt.Sprintf(":%d", *port)
	server := &http.Server{Addr: addr, Handler: mux}

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		fmt.Println("\n正在关闭服务器...")
		server.Close()
	}()

	fmt.Printf("🥊 拳击馆管理系统已启动: http://localhost:%d\n", *port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("服务器错误: %v", err)
	}
}
