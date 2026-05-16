# 开源项目贡献追踪平台 - 技术架构文档

## 1. 架构设计

```mermaid
flowchart TD
    subgraph Frontend["前端层"]
        HTML["HTML 页面"]
        CSS["CSS 样式"]
        JS["JavaScript 交互"]
        SVG["SVG 依赖图渲染"]
    end
    
    subgraph Backend["后端层 (Go)"]
        Router["HTTP Router (net/http)"]
        Handler["Request Handlers"]
        Service["业务逻辑层"]
        GitHub["GitHub API Client"]
        Parser["依赖解析器 (package.json/go.mod)"]
    end
    
    subgraph Data["数据层"]
        SQLite["SQLite 数据库"]
        DB["go-sqlite3 驱动"]
    end
    
    subgraph External["外部服务"]
        GitHubAPI["GitHub REST API"]
    end
    
    HTML --> Router
    CSS --> HTML
    JS --> Router
    SVG --> JS
    
    Router --> Handler
    Handler --> Service
    Service --> GitHub
    Service --> Parser
    Service --> DB
    
    DB --> SQLite
    GitHub --> GitHubAPI
```

## 2. 技术描述

- **前端**：原生 HTML5 + CSS3 + JavaScript (ES6+)，无框架依赖
- **后端**：Go 1.21+，使用标准库 net/http，仅依赖 github.com/mattn/go-sqlite3
- **数据库**：SQLite 3，单文件数据库
- **外部 API**：GitHub REST API (api.github.com)
- **部署方式**：单二进制文件，go run main.go 启动
- **访问地址**：http://localhost:8080

## 3. 路由定义

| 路由路径 | HTTP 方法 | 用途 |
|----------|-----------|------|
| / | GET | 首页（项目列表） |
| /static/* | GET | 静态资源服务 |
| /api/projects | GET | 获取所有项目列表 |
| /api/projects | POST | 注册新项目 |
| /api/projects/{id} | GET | 获取单个项目详情 |
| /api/projects/{id}/sync | POST | 触发项目数据同步 |
| /api/contributors | GET | 获取贡献者列表（支持分页和筛选） |
| /api/contributors/{login} | GET | 获取贡献者详情 |
| /api/leaderboard | GET | 获取排行榜数据（支持时间范围） |
| /api/achievements | GET | 获取所有成就定义 |
| /api/dependencies | GET | 获取项目依赖图数据 |

## 4. API 响应格式

统一使用 JSON 格式响应：

```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

### 数据类型定义

```typescript
// 项目
interface Project {
  id: number;
  name: string;
  github_url: string;
  description: string;
  stars: number;
  forks: number;
  last_synced_at: string;
  created_at: string;
}

// 贡献者
interface Contributor {
  id: number;
  login: string;
  avatar_url: string;
  total_commits: number;
  total_projects: number;
  first_contribution_at: string;
  last_contribution_at: string;
}

// 贡献记录
interface Contribution {
  id: number;
  contributor_id: number;
  project_id: number;
  commits: number;
  date: string;
}

// 成就
interface Achievement {
  id: string;
  name: string;
  description: string;
  icon: string;
  condition: string;
}

// 依赖关系
interface Dependency {
  from_project: string;
  to_project: string;
  type: string;
}
```

## 5. 后端架构分层

```mermaid
flowchart LR
    A["HTTP Handler"] --> B["Service 层"]
    B --> C["Repository 层"]
    C --> D["SQLite DB"]
    B --> E["GitHub Client"]
    B --> F["Dependency Parser"]
```

### 目录结构
```
.
├── main.go              # 程序入口
├── go.mod
├── go.sum
├── static/              # 前端静态文件
│   ├── index.html
│   ├── css/
│   │   └── style.css
│   └── js/
│       └── app.js
├── internal/
│   ├── handler/         # HTTP 处理器
│   ├── service/         # 业务逻辑
│   ├── repository/      # 数据访问
│   ├── model/           # 数据模型
│   └── github/          # GitHub API 客户端
└── data/                # SQLite 数据库文件目录
```

## 6. 数据模型

### 6.1 ER 图

```mermaid
erDiagram
    PROJECTS {
        INTEGER id PK
        TEXT name
        TEXT github_url
        TEXT description
        INTEGER stars
        INTEGER forks
        TEXT last_synced_at
        TEXT created_at
    }
    
    CONTRIBUTORS {
        INTEGER id PK
        TEXT login UK
        TEXT avatar_url
        INTEGER total_commits
        INTEGER total_projects
        TEXT first_contribution_at
        TEXT last_contribution_at
    }
    
    CONTRIBUTIONS {
        INTEGER id PK
        INTEGER contributor_id FK
        INTEGER project_id FK
        INTEGER commits
        TEXT date
    }
    
    ACHIEVEMENTS {
        TEXT id PK
        TEXT name
        TEXT description
        TEXT icon
        TEXT condition_type
    }
    
    CONTRIBUTOR_ACHIEVEMENTS {
        INTEGER id PK
        INTEGER contributor_id FK
        TEXT achievement_id FK
        TEXT unlocked_at
    }
    
    DEPENDENCIES {
        INTEGER id PK
        INTEGER from_project_id FK
        INTEGER to_project_id FK
        TEXT dependency_type
    }
    
    PROJECTS ||--o{ CONTRIBUTIONS : has
    CONTRIBUTORS ||--o{ CONTRIBUTIONS : makes
    CONTRIBUTORS ||--o{ CONTRIBUTOR_ACHIEVEMENTS : unlocks
    ACHIEVEMENTS ||--o{ CONTRIBUTOR_ACHIEVEMENTS : ""
    PROJECTS ||--o{ DEPENDENCIES : depends_on
```

### 6.2 DDL 语句

```sql
-- 项目表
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

-- 贡献者表
CREATE TABLE IF NOT EXISTS contributors (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    login TEXT NOT NULL UNIQUE,
    avatar_url TEXT,
    total_commits INTEGER DEFAULT 0,
    total_projects INTEGER DEFAULT 0,
    first_contribution_at TEXT,
    last_contribution_at TEXT
);

-- 贡献记录表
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

-- 成就表
CREATE TABLE IF NOT EXISTS achievements (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT NOT NULL,
    icon TEXT NOT NULL,
    condition_type TEXT NOT NULL
);

-- 贡献者成就关联表
CREATE TABLE IF NOT EXISTS contributor_achievements (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    contributor_id INTEGER NOT NULL,
    achievement_id TEXT NOT NULL,
    unlocked_at TEXT NOT NULL,
    FOREIGN KEY (contributor_id) REFERENCES contributors(id),
    FOREIGN KEY (achievement_id) REFERENCES achievements(id),
    UNIQUE(contributor_id, achievement_id)
);

-- 依赖关系表
CREATE TABLE IF NOT EXISTS dependencies (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    from_project_id INTEGER NOT NULL,
    to_project_id INTEGER NOT NULL,
    dependency_type TEXT NOT NULL,
    FOREIGN KEY (from_project_id) REFERENCES projects(id),
    FOREIGN KEY (to_project_id) REFERENCES projects(id),
    UNIQUE(from_project_id, to_project_id)
);

-- 索引
CREATE INDEX IF NOT EXISTS idx_contributions_date ON contributions(date);
CREATE INDEX IF NOT EXISTS idx_contributions_contributor ON contributions(contributor_id);
CREATE INDEX IF NOT EXISTS idx_contributions_project ON contributions(project_id);

-- 初始化成就数据
INSERT OR IGNORE INTO achievements (id, name, description, icon, condition_type) VALUES
('first_contribution', '初心者', '完成首次开源贡献', '🌟', 'first_contribution'),
('streak_30_days', '坚持不懈', '连续30天有贡献记录', '🔥', 'streak_30_days'),
('projects_10', '社交达人', '参与超过10个项目', '👥', 'projects_10'),
('projects_50', '开源活跃者', '参与超过50个项目', '🎯', 'projects_50'),
('projects_100', '开源大牛', '参与超过100个项目', '🏆', 'projects_100'),
('commits_100', '百次贡献', '总提交数超过100次', '💯', 'commits_100'),
('commits_1000', '千次贡献', '总提交数超过1000次', '🚀', 'commits_1000'),
('star_project', '明星项目', '贡献的项目获得超过1000 star', '⭐', 'star_project');
```
