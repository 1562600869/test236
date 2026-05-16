package service

import (
	"fmt"
	"github-contribution-tracker/internal/github"
	"github-contribution-tracker/internal/model"
	"github-contribution-tracker/internal/repository"
	"strings"
	"time"
)

type Service struct {
	repo        *repository.Repository
	github      *github.Client
	taskManager *TaskManager
}

func NewService(repo *repository.Repository, githubClient *github.Client) *Service {
	return &Service{
		repo:        repo,
		github:      githubClient,
		taskManager: NewTaskManager(),
	}
}

func (s *Service) GetTaskManager() *TaskManager {
	return s.taskManager
}

func (s *Service) RegisterProject(name, githubURL, description string) (*model.Project, error) {
	project := &model.Project{
		Name:        name,
		GitHubURL:   githubURL,
		Description: description,
	}

	if err := s.repo.CreateProject(project); err != nil {
		return nil, err
	}

	go s.StartSyncTask(project.ID)

	return project, nil
}

func (s *Service) GetAllProjects() ([]model.Project, error) {
	return s.repo.GetAllProjects()
}

func (s *Service) GetProjectByID(id int64) (*model.Project, error) {
	return s.repo.GetProjectByID(id)
}

func (s *Service) StartSyncTask(projectID int64) string {
	task := s.taskManager.CreateTask(projectID)

	go s.executeSyncTask(task.ID, projectID)

	return task.ID
}

func (s *Service) executeSyncTask(taskID string, projectID int64) {
	s.taskManager.SetRunning(taskID)
	s.taskManager.UpdateProgress(taskID, 10, "开始同步项目信息")

	project, err := s.repo.GetProjectByID(projectID)
	if err != nil {
		s.taskManager.SetFailed(taskID, "获取项目信息失败: "+err.Error())
		return
	}

	owner, repoName, err := s.github.ExtractOwnerAndRepo(project.GitHubURL)
	if err != nil {
		s.taskManager.SetFailed(taskID, "解析GitHub URL失败: "+err.Error())
		return
	}

	s.taskManager.UpdateProgress(taskID, 20, "获取仓库信息")

	repoData, notModified, err := s.github.GetRepo(owner, repoName)
	if err != nil {
		s.taskManager.SetFailed(taskID, "获取仓库信息失败: "+err.Error())
		return
	}

	if !notModified {
		project.Stars = repoData.Stars
		project.Forks = repoData.Forks
		project.LastSyncedAt = time.Now()

		if err := s.repo.UpdateProject(project); err != nil {
			s.taskManager.SetFailed(taskID, "更新项目信息失败: "+err.Error())
			return
		}
	}

	s.taskManager.UpdateProgress(taskID, 30, "获取贡献者列表")

	contributors, notModified, err := s.github.GetContributors(owner, repoName)
	if err != nil {
		s.taskManager.SetFailed(taskID, "获取贡献者列表失败: "+err.Error())
		return
	}

	changedContributors := make(map[int64]bool)
	total := len(contributors)

	for i, ghContrib := range contributors {
		progress := 30 + (i * 50 / total)
		s.taskManager.UpdateProgress(taskID, progress, fmt.Sprintf("同步贡献者 %d/%d: %s", i+1, total, ghContrib.Login))

		contributor := &model.Contributor{
			Login:     ghContrib.Login,
			AvatarURL: fmt.Sprintf("https://github.com/%s.png", ghContrib.Login),
		}
		if err := s.repo.UpsertContributor(contributor); err != nil {
			continue
		}

		commitsByDate, _, err := s.github.GetContributorStats(owner, repoName, ghContrib.Login)
		if err != nil {
			continue
		}

		hasChanges := false
		for dateStr, commits := range commitsByDate {
			date, _ := time.Parse("2006-01-02", dateStr)
			contribution := &model.Contribution{
				ContributorID: contributor.ID,
				ProjectID:     projectID,
				Commits:       commits,
				Date:          date,
			}
			if err := s.repo.UpsertContribution(contribution); err == nil {
				hasChanges = true
			}
		}

		if hasChanges {
			s.repo.UpdateContributorStats(contributor.ID)
			changedContributors[contributor.ID] = true
		}
	}

	s.taskManager.UpdateProgress(taskID, 85, "检查成就解锁")

	for contributorID := range changedContributors {
		s.CheckAndUnlockAchievements(contributorID)
	}

	s.taskManager.UpdateProgress(taskID, 95, "解析依赖关系")

	go s.ParseAndStoreDependencies(projectID, owner, repoName)

	s.taskManager.SetCompleted(taskID, fmt.Sprintf("同步完成，共处理 %d 位贡献者", total))
}

func (s *Service) GetAllContributors() ([]model.Contributor, error) {
	return s.repo.GetAllContributors()
}

func (s *Service) GetContributorByLogin(login string) (*model.Contributor, error) {
	contributor, err := s.repo.GetContributorByLogin(login)
	if err != nil {
		return nil, err
	}

	achievements, err := s.repo.GetContributorAchievements(contributor.ID)
	if err == nil {
		contributor.Achievements = achievements
	}

	return contributor, nil
}

func (s *Service) GetLeaderboard(timeRange string) ([]model.Contributor, error) {
	return s.repo.GetLeaderboard(timeRange)
}

func (s *Service) GetAllAchievements() ([]model.Achievement, error) {
	return s.repo.GetAllAchievements()
}

func (s *Service) CheckAndUnlockAchievements(contributorID int64) error {
	contributor, err := s.repo.GetContributorByLogin(fmt.Sprintf("%d", contributorID))
	if err != nil {
		contributor = &model.Contributor{ID: contributorID}
	}

	contributions, err := s.repo.GetContributionsByContributor(contributorID)
	if err != nil {
		return err
	}

	if len(contributions) > 0 {
		s.repo.AddContributorAchievement(contributorID, "first_contribution")
	}

	if len(contributions) >= 30 {
		s.repo.AddContributorAchievement(contributorID, "streak_30_days")
	}

	totalCommits := 0
	for _, c := range contributions {
		totalCommits += c.Commits
	}

	if totalCommits >= 100 {
		s.repo.AddContributorAchievement(contributorID, "commits_100")
	}
	if totalCommits >= 1000 {
		s.repo.AddContributorAchievement(contributorID, "commits_1000")
	}

	s.repo.UpdateContributorStats(contributorID)
	contributor, _ = s.repo.GetContributorByLogin(contributor.Login)

	if contributor != nil {
		if contributor.TotalProjects >= 10 {
			s.repo.AddContributorAchievement(contributorID, "projects_10")
		}
		if contributor.TotalProjects >= 50 {
			s.repo.AddContributorAchievement(contributorID, "projects_50")
		}
		if contributor.TotalProjects >= 100 {
			s.repo.AddContributorAchievement(contributorID, "projects_100")
		}
	}

	return nil
}

func (s *Service) ParseAndStoreDependencies(projectID int64, owner, repo string) error {
	projects, _ := s.repo.GetAllProjects()
	projectMap := make(map[string]int64)
	for _, p := range projects {
		o, r, err := s.github.ExtractOwnerAndRepo(p.GitHubURL)
		if err == nil {
			projectMap[fmt.Sprintf("%s/%s", o, r)] = p.ID
		}
	}

	pkgJSON, err := s.github.GetPackageJSON(owner, repo)
	if err == nil {
		if deps, ok := pkgJSON["dependencies"].(map[string]interface{}); ok {
			for depName := range deps {
				if strings.HasPrefix(depName, "@") {
					parts := strings.Split(depName, "/")
					if len(parts) >= 2 {
						key := fmt.Sprintf("%s/%s", parts[0], parts[1])
						if depID, exists := projectMap[key]; exists {
							dependency := &model.Dependency{
								FromProjectID:  projectID,
								ToProjectID:    depID,
								DependencyType: "npm",
							}
							s.repo.UpsertDependency(dependency)
						}
					}
				}
			}
		}
	}

	goModContent, err := s.github.GetGoMod(owner, repo)
	if err == nil {
		lines := strings.Split(goModContent, "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "require") || (!strings.HasPrefix(line, "module") && !strings.HasPrefix(line, "go") && !strings.HasPrefix(line, "//") && strings.Contains(line, "/")) {
				parts := strings.Fields(line)
				if len(parts) >= 1 && strings.Contains(parts[0], "/") {
					if depID, exists := projectMap[parts[0]]; exists {
						dependency := &model.Dependency{
							FromProjectID:  projectID,
							ToProjectID:    depID,
							DependencyType: "go",
						}
						s.repo.UpsertDependency(dependency)
					}
				}
			}
		}
	}

	return nil
}

func (s *Service) GetAllDependencies() ([]model.Dependency, error) {
	return s.repo.GetAllDependencies()
}
