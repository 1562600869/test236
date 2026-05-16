package model

import (
	"database/sql"
	"time"
)

type Project struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	GitHubURL   string    `json:"github_url"`
	Description string    `json:"description"`
	Stars       int       `json:"stars"`
	Forks       int       `json:"forks"`
	LastSyncedAt time.Time `json:"last_synced_at"`
	CreatedAt   time.Time `json:"created_at"`
}

type Contributor struct {
	ID                  int64     `json:"id"`
	Login               string    `json:"login"`
	AvatarURL           string    `json:"avatar_url"`
	TotalCommits        int       `json:"total_commits"`
	TotalProjects       int       `json:"total_projects"`
	FirstContributionAt time.Time `json:"first_contribution_at"`
	LastContributionAt  time.Time `json:"last_contribution_at"`
	Achievements        []Achievement `json:"achievements,omitempty"`
}

type Contribution struct {
	ID            int64     `json:"id"`
	ContributorID int64     `json:"contributor_id"`
	ProjectID     int64     `json:"project_id"`
	Commits       int       `json:"commits"`
	Date          time.Time `json:"date"`
}

type Achievement struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Icon          string    `json:"icon"`
	ConditionType string    `json:"condition_type"`
	UnlockedAt    time.Time `json:"unlocked_at,omitempty"`
}

type Dependency struct {
	ID             int64  `json:"id"`
	FromProjectID  int64  `json:"from_project_id"`
	ToProjectID    int64  `json:"to_project_id"`
	FromProjectName string `json:"from_project_name,omitempty"`
	ToProjectName   string `json:"to_project_name,omitempty"`
	DependencyType string `json:"dependency_type"`
}

type GitHubRepo struct {
	Name        string `json:"name"`
	FullName    string `json:"full_name"`
	Description string `json:"description"`
	Stars       int    `json:"stargazers_count"`
	Forks       int    `json:"forks_count"`
}

type GitHubContributor struct {
	Login      string `json:"login"`
	AvatarURL  string `json:"avatar_url"`
	Contributions int `json:"contributions"`
}

type APIResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
)

type SyncTask struct {
	ID        string     `json:"task_id"`
	ProjectID int64      `json:"project_id"`
	Status    TaskStatus `json:"status"`
	Progress  int        `json:"progress"`
	Message   string     `json:"message"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func InitDB(db *sql.DB) error {
	createTablesSQL := `
	CREATE TABLE IF NOT EXISTS projects (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		github_url TEXT NOT NULL UNIQUE,
		description TEXT,
		stars INTEGER DEFAULT 0,
		forks INTEGER DEFAULT 0,
		last_synced_at TEXT,
		created_at TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS contributors (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		login TEXT NOT NULL UNIQUE,
		avatar_url TEXT,
		total_commits INTEGER DEFAULT 0,
		total_projects INTEGER DEFAULT 0,
		first_contribution_at TEXT,
		last_contribution_at TEXT
	);

	CREATE TABLE IF NOT EXISTS contributions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		contributor_id INTEGER NOT NULL,
		project_id INTEGER NOT NULL,
		commits INTEGER DEFAULT 0,
		date TEXT NOT NULL,
		FOREIGN KEY (contributor_id) REFERENCES contributors(id),
		FOREIGN KEY (project_id) REFERENCES projects(id),
		UNIQUE(contributor_id, project_id, date)
	);

	CREATE TABLE IF NOT EXISTS achievements (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		description TEXT NOT NULL,
		icon TEXT NOT NULL,
		condition_type TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS contributor_achievements (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		contributor_id INTEGER NOT NULL,
		achievement_id TEXT NOT NULL,
		unlocked_at TEXT NOT NULL,
		FOREIGN KEY (contributor_id) REFERENCES contributors(id),
		FOREIGN KEY (achievement_id) REFERENCES achievements(id),
		UNIQUE(contributor_id, achievement_id)
	);

	CREATE TABLE IF NOT EXISTS dependencies (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		from_project_id INTEGER NOT NULL,
		to_project_id INTEGER NOT NULL,
		dependency_type TEXT NOT NULL,
		FOREIGN KEY (from_project_id) REFERENCES projects(id),
		FOREIGN KEY (to_project_id) REFERENCES projects(id),
		UNIQUE(from_project_id, to_project_id)
	);

	CREATE INDEX IF NOT EXISTS idx_contributions_date ON contributions(date);
	CREATE INDEX IF NOT EXISTS idx_contributions_contributor ON contributions(contributor_id);
	CREATE INDEX IF NOT EXISTS idx_contributions_project ON contributions(project_id);
	`

	_, err := db.Exec(createTablesSQL)
	if err != nil {
		return err
	}

	initAchievementsSQL := `
	INSERT OR IGNORE INTO achievements (id, name, description, icon, condition_type) VALUES
	('first_contribution', '初心者', '完成首次开源贡献', '🌟', 'first_contribution'),
	('streak_30_days', '坚持不懈', '连续30天有贡献记录', '🔥', 'streak_30_days'),
	('projects_10', '社交达人', '参与超过10个项目', '👥', 'projects_10'),
	('projects_50', '开源活跃者', '参与超过50个项目', '🎯', 'projects_50'),
	('projects_100', '开源大牛', '参与超过100个项目', '🏆', 'projects_100'),
	('commits_100', '百次贡献', '总提交数超过100次', '💯', 'commits_100'),
	('commits_1000', '千次贡献', '总提交数超过1000次', '🚀', 'commits_1000'),
	('star_project', '明星项目', '贡献的项目获得超过1000 star', '⭐', 'star_project');
	`

	_, err = db.Exec(initAchievementsSQL)
	return err
}

func ParseTime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

func FormatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}
