## 1. 架构设计

```mermaid
graph TB
    subgraph "前端 - 原生JS"
        A["index.html + app.js"]
    end
    subgraph "后端 - Go"
        B["HTTP路由"]
        C["业务逻辑"]
        D["数据访问"]
    end
    subgraph "数据层"
        E["SQLite (go-sqlite3)"]
    end
    A -->|fetch API| B
    B --> C
    C --> D
    D --> E
```

## 2. 技术说明

- **前端**：原生 HTML/CSS/JS，无框架依赖
- **后端**：Go 标准库 + go-sqlite3 驱动
- **数据库**：SQLite（通过 go-sqlite3 CGO 驱动）
- **启动方式**：`go run main.go --port 6600`

## 3. 路由定义

| 路由 | 方法 | 用途 |
|------|------|------|
| `/` | GET | 主页面(HTML) |
| `/api/students` | GET | 获取学员列表(支持?weight_class=筛选) |
| `/api/students` | POST | 新增学员 |
| `/api/students/{id}` | PUT | 更新学员 |
| `/api/students/{id}` | DELETE | 删除学员 |
| `/api/trainings` | GET | 获取训练记录(支持?month=YYYY-MM筛选) |
| `/api/trainings` | POST | 新增训练记录 |
| `/api/trainings/{id}` | DELETE | 删除训练记录 |
| `/api/trainings/stats` | GET | 本月训练类型统计 |
| `/api/weights` | GET | 获取称重记录(支持?student_id=筛选) |
| `/api/weights` | POST | 新增称重记录 |

## 4. API定义

### 学员 (Student)

```go
type Student struct {
    ID          int64  `json:"id"`
    Nickname    string `json:"nickname"`
    Weight      int    `json:"weight"`
    WeightClass string `json:"weight_class"`
    Age         int    `json:"age"`
    CreatedAt   string `json:"created_at"`
}
```

POST/PUT 请求体: `{ "nickname": "张三", "weight": 68, "age": 25 }`
- `weight_class` 由后端根据 weight 自动计算

### 训练记录 (Training)

```go
type Training struct {
    ID           int64  `json:"id"`
    StudentID    int64  `json:"student_id"`
    StudentName  string `json:"student_name"`
    Date         string `json:"date"`
    Type         string `json:"type"`
    Duration     int    `json:"duration"`
    CoachComment string `json:"coach_comment"`
}
```

POST 请求体: `{ "student_id": 1, "date": "2026-05-30", "type": "技术", "duration": 60, "coach_comment": "出拳节奏有进步" }`

### 称重记录 (WeightRecord)

```go
type WeightRecord struct {
    ID        int64  `json:"id"`
    StudentID int64  `json:"student_id"`
    StudentName string `json:"student_name"`
    Weight    int    `json:"weight"`
    Date      string `json:"date"`
}
```

POST 请求体: `{ "student_id": 1, "weight": 68, "date": "2026-05-30" }`

### 训练统计 (TrainingStats)

```go
type TrainingStats struct {
    Type     string `json:"type"`
    Duration int    `json:"duration"`
    Count    int    `json:"count"`
}
```

## 5. 服务器架构图

```mermaid
graph LR
    A["main.go"] --> B["路由分发"]
    B --> C["学员Handler"]
    B --> D["训练Handler"]
    B --> E["称重Handler"]
    C --> F["学员Service"]
    D --> G["训练Service"]
    E --> H["称重Service"]
    F --> I["SQLite"]
    G --> I
    H --> I
```

## 6. 数据模型

### 6.1 数据模型定义

```mermaid
erdiag
    "students" {
        int64 id PK
        string nickname
        int weight
        string weight_class
        int age
        string created_at
    }
    "trainings" {
        int64 id PK
        int64 student_id FK
        string date
        string type
        int duration
        string coach_comment
    }
    "weight_records" {
        int64 id PK
        int64 student_id FK
        int weight
        string date
    }
    "students" ||--o{ "trainings" : "has"
    "students" ||--o{ "weight_records" : "has"
```

### 6.2 数据定义语言

```sql
CREATE TABLE IF NOT EXISTS students (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    nickname TEXT NOT NULL,
    weight INTEGER NOT NULL,
    weight_class TEXT NOT NULL,
    age INTEGER NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS trainings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    student_id INTEGER NOT NULL,
    date TEXT NOT NULL,
    type TEXT NOT NULL CHECK(type IN ('体能', '技术', '对练', '沙包')),
    duration INTEGER NOT NULL,
    coach_comment TEXT DEFAULT '',
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS weight_records (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    student_id INTEGER NOT NULL,
    weight INTEGER NOT NULL,
    date TEXT NOT NULL,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_trainings_student ON trainings(student_id);
CREATE INDEX IF NOT EXISTS idx_trainings_date ON trainings(date);
CREATE INDEX IF NOT EXISTS idx_weight_records_student ON weight_records(student_id);
CREATE INDEX IF NOT EXISTS idx_weight_records_date ON weight_records(date);
CREATE INDEX IF NOT EXISTS idx_students_weight_class ON students(weight_class);
```

## 7. 项目文件结构

```
.
├── main.go              # 入口、路由、静态文件服务
├── db.go                # 数据库初始化与操作
├── handlers.go          # HTTP处理函数
├── models.go            # 数据模型定义
├── go.mod
├── go.sum
└── static/
    ├── index.html       # 单页应用
    ├── style.css        # 样式
    └── app.js           # 前端逻辑
```
