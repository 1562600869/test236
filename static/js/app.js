class App {
    constructor() {
        this.currentRange = 'all';
        this.init();
    }

    init() {
        this.setupNavigation();
        this.setupModals();
        this.setupForm();
        this.setupFilters();
        this.loadProjects();
        this.loadLeaderboard();
        this.loadAchievements();
        this.loadDependencies();
    }

    setupNavigation() {
        document.querySelectorAll('.nav-link').forEach(link => {
            link.addEventListener('click', (e) => {
                e.preventDefault();
                const targetId = link.getAttribute('href').substring(1);
                
                document.querySelectorAll('.nav-link').forEach(l => l.classList.remove('active'));
                link.classList.add('active');
                
                document.querySelectorAll('.section').forEach(s => s.classList.remove('active'));
                document.getElementById(targetId).classList.add('active');
            });
        });
    }

    setupModals() {
        const addProjectBtn = document.getElementById('addProjectBtn');
        const projectModal = document.getElementById('projectModal');
        const contributorModal = document.getElementById('contributorModal');
        const closeButtons = document.querySelectorAll('.close');

        addProjectBtn.addEventListener('click', () => {
            projectModal.style.display = 'block';
        });

        closeButtons.forEach(btn => {
            btn.addEventListener('click', () => {
                projectModal.style.display = 'none';
                contributorModal.style.display = 'none';
            });
        });

        window.addEventListener('click', (e) => {
            if (e.target === projectModal) projectModal.style.display = 'none';
            if (e.target === contributorModal) contributorModal.style.display = 'none';
        });
    }

    setupForm() {
        const form = document.getElementById('projectForm');
        form.addEventListener('submit', async (e) => {
            e.preventDefault();
            
            const projectData = {
                name: document.getElementById('projectName').value,
                github_url: document.getElementById('githubUrl').value,
                description: document.getElementById('description').value
            };

            try {
                const response = await fetch('/api/projects', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify(projectData)
                });
                
                const result = await response.json();
                if (result.code === 201) {
                    document.getElementById('projectModal').style.display = 'none';
                    form.reset();
                    this.loadProjects();
                } else {
                    alert('添加失败: ' + result.message);
                }
            } catch (error) {
                alert('请求失败: ' + error.message);
            }
        });
    }

    setupFilters() {
        document.querySelectorAll('.filter-btn').forEach(btn => {
            btn.addEventListener('click', () => {
                document.querySelectorAll('.filter-btn').forEach(b => b.classList.remove('active'));
                btn.classList.add('active');
                this.currentRange = btn.dataset.range;
                this.loadLeaderboard();
            });
        });
    }

    async loadProjects() {
        try {
            const response = await fetch('/api/projects');
            const result = await response.json();
            const projects = result.data || [];
            
            const grid = document.getElementById('projectsGrid');
            
            if (projects.length === 0) {
                grid.innerHTML = `
                    <div class="empty-state" style="grid-column: 1/-1;">
                        <div class="icon">📦</div>
                        <p>暂无项目，点击上方按钮添加第一个项目吧！</p>
                    </div>
                `;
                return;
            }

            grid.innerHTML = projects.map(project => `
                <div class="project-card">
                    <h3>${this.escapeHtml(project.name)}</h3>
                    <p>${this.escapeHtml(project.description || '暂无描述')}</p>
                    <div class="project-stats">
                        <span class="stat">⭐ ${project.stars || 0}</span>
                        <span class="stat">🍴 ${project.forks || 0}</span>
                    </div>
                    <button class="sync-btn" data-id="${project.id}" onclick="app.syncProject(${project.id}, this)">
                        同步数据
                    </button>
                </div>
            `).join('');
        } catch (error) {
            console.error('加载项目失败:', error);
        }
    }

    async syncProject(projectId, button) {
        button.disabled = true;
        button.textContent = '启动同步...';

        try {
            const response = await fetch(`/api/projects/${projectId}/sync`, { method: 'POST' });
            const result = await response.json();
            const taskId = result.data.task_id;

            this.pollTaskStatus(taskId, button);
        } catch (error) {
            console.error('启动同步失败:', error);
            button.disabled = false;
            button.textContent = '同步数据';
        }
    }

    async pollTaskStatus(taskId, button) {
        const pollInterval = 500;

        const poll = async () => {
            try {
                const response = await fetch(`/api/tasks/${taskId}`);
                const result = await response.json();
                const task = result.data;

                if (task.status === 'completed' || task.status === 'failed') {
                    button.textContent = task.message;
                    button.disabled = false;
                    
                    if (task.status === 'completed') {
                        setTimeout(() => {
                            button.textContent = '同步数据';
                            this.loadProjects();
                            this.loadLeaderboard();
                            this.loadDependencies();
                        }, 2000);
                    } else {
                        setTimeout(() => {
                            button.textContent = '同步数据';
                        }, 3000);
                    }
                    return;
                }

                button.textContent = `${task.message} (${task.progress}%)`;
                setTimeout(poll, pollInterval);
            } catch (error) {
                console.error('查询任务状态失败:', error);
                button.disabled = false;
                button.textContent = '同步数据';
            }
        };

        poll();
    }

    async loadLeaderboard() {
        try {
            const response = await fetch(`/api/leaderboard?range=${this.currentRange}`);
            const result = await response.json();
            const contributors = result.data || [];
            
            const list = document.getElementById('leaderboardList');
            
            if (contributors.length === 0) {
                list.innerHTML = `
                    <div class="empty-state">
                        <div class="icon">🏆</div>
                        <p>暂无贡献者数据，请先添加项目并同步！</p>
                    </div>
                `;
                return;
            }

            list.innerHTML = contributors.map((contributor, index) => `
                <div class="leaderboard-item" onclick="app.showContributorDetail('${contributor.login}')">
                    <div class="rank rank-${index < 3 ? (index + 1) : 'other'}">${index + 1}</div>
                    <img src="${contributor.avatar_url || `https://github.com/${contributor.login}.png`}" alt="${contributor.login}" class="avatar" onerror="this.src='data:image/svg+xml,<svg xmlns=%22http://www.w3.org/2000/svg%22 viewBox=%220 0 100 100%22><rect fill=%22%23ddd%22 width=%22100%22 height=%22100%22/></svg>'">
                    <div class="contributor-info">
                        <h4>${this.escapeHtml(contributor.login)}</h4>
                        <p>开源贡献者</p>
                    </div>
                    <div class="contributor-stats">
                        <div class="contributor-stat">
                            <div class="value">${contributor.total_commits || 0}</div>
                            <div class="label">提交数</div>
                        </div>
                        <div class="contributor-stat">
                            <div class="value">${contributor.total_projects || 0}</div>
                            <div class="label">项目数</div>
                        </div>
                    </div>
                </div>
            `).join('');
        } catch (error) {
            console.error('加载排行榜失败:', error);
        }
    }

    async showContributorDetail(login) {
        try {
            const response = await fetch(`/api/contributors/${login}`);
            const result = await response.json();
            const contributor = result.data;
            
            const modal = document.getElementById('contributorModal');
            const detail = document.getElementById('contributorDetail');
            
            const achievements = contributor.achievements || [];
            const achievementsHtml = achievements.length > 0 
                ? achievements.map(a => `
                    <div class="achievement-mini">
                        <span class="icon">${a.icon}</span>
                        <span>${a.name}</span>
                    </div>
                `).join('')
                : '<p style="color: #999;">暂无成就</p>';

            detail.innerHTML = `
                <div class="contributor-profile">
                    <img src="${contributor.avatar_url || `https://github.com/${login}.png`}" alt="${login}" class="avatar-large" onerror="this.src='data:image/svg+xml,<svg xmlns=%22http://www.w3.org/2000/svg%22 viewBox=%220 0 100 100%22><rect fill=%22%23ddd%22 width=%22100%22 height=%22100%22/></svg>'">
                    <h2>${this.escapeHtml(contributor.login)}</h2>
                    <div class="profile-stats">
                        <div class="profile-stat">
                            <div class="value">${contributor.total_commits || 0}</div>
                            <div class="label">总提交数</div>
                        </div>
                        <div class="profile-stat">
                            <div class="value">${contributor.total_projects || 0}</div>
                            <div class="label">参与项目数</div>
                        </div>
                    </div>
                    <div class="contributor-achievements">
                        <h3>🏅 获得的成就</h3>
                        <div class="achievements-mini">
                            ${achievementsHtml}
                        </div>
                    </div>
                </div>
            `;
            
            modal.style.display = 'block';
        } catch (error) {
            console.error('加载贡献者详情失败:', error);
        }
    }

    async loadAchievements() {
        try {
            const response = await fetch('/api/achievements');
            const result = await response.json();
            const achievements = result.data || [];
            
            const grid = document.getElementById('achievementsGrid');
            
            if (achievements.length === 0) {
                grid.innerHTML = `
                    <div class="empty-state" style="grid-column: 1/-1;">
                        <div class="icon">🎖️</div>
                        <p>暂无成就数据！</p>
                    </div>
                `;
                return;
            }

            grid.innerHTML = achievements.map(achievement => `
                <div class="achievement-card">
                    <div class="achievement-icon">${achievement.icon || '🏆'}</div>
                    <h4>${this.escapeHtml(achievement.name)}</h4>
                    <p>${this.escapeHtml(achievement.description)}</p>
                </div>
            `).join('');
        } catch (error) {
            console.error('加载成就失败:', error);
        }
    }

    async loadDependencies() {
        try {
            const [depsResponse, projectsResponse] = await Promise.all([
                fetch('/api/dependencies'),
                fetch('/api/projects')
            ]);
            
            const depsResult = await depsResponse.json();
            const projectsResult = await projectsResponse.json();
            
            const dependencies = depsResult.data || [];
            const projects = projectsResult.data || [];
            
            this.renderDependencyGraph(projects, dependencies);
        } catch (error) {
            console.error('加载依赖关系失败:', error);
        }
    }

    renderDependencyGraph(projects, dependencies) {
        const svg = document.getElementById('graphSvg');
        const width = svg.clientWidth || 800;
        const height = svg.clientHeight || 500;
        
        const projectMap = {};
        projects.forEach(p => {
            projectMap[p.id] = p.name;
        });

        const nodes = projects.map((p, i) => ({
            id: p.id,
            name: p.name,
            x: 100 + Math.random() * (width - 200),
            y: 100 + Math.random() * (height - 200)
        }));

        const nodeMap = {};
        nodes.forEach(n => nodeMap[n.id] = n);

        const edges = dependencies.map(d => ({
            from: d.from_project_id,
            to: d.to_project_id,
            type: d.dependency_type
        })).filter(e => nodeMap[e.from] && nodeMap[e.to]);

        let svgContent = `
            <defs>
                <marker id="arrow" viewBox="0 -5 10 10" refX="18" refY="0" markerWidth="6" markerHeight="6" orient="auto">
                    <path d="M0,-5L10,0L0,5" class="arrow"/>
                </marker>
            </defs>
        `;

        edges.forEach(edge => {
            const from = nodeMap[edge.from];
            const to = nodeMap[edge.to];
            svgContent += `
                <line class="edge" x1="${from.x}" y1="${from.y}" x2="${to.x}" y2="${to.y}" marker-end="url(#arrow)"/>
            `;
        });

        const colors = ['#667eea', '#764ba2', '#f093fb', '#f5576c', '#4facfe', '#43e97b'];
        nodes.forEach((node, i) => {
            svgContent += `
                <g class="node">
                    <circle cx="${node.x}" cy="${node.y}" r="30" fill="${colors[i % colors.length]}"/>
                    <text x="${node.x}" y="${node.y + 5}" text-anchor="middle" class="node-label" fill="white">
                        ${node.name.length > 8 ? node.name.substring(0, 8) + '...' : node.name}
                    </text>
                </g>
            `;
        });

        svg.innerHTML = svgContent;
    }

    escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text;
        return div.innerHTML;
    }
}

const app = new App();
