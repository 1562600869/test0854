let allStudents = [];

const API = '/api';

const focusMap = {
  '蝇量级': '速度与灵活性',
  '羽量级': '速度与爆发力',
  '轻量级': '技术与耐力',
  '中量级': '力量与战术',
  '重量级': '力量与防守'
};

const typeColors = {
  '体能': '#2a9d8f',
  '技术': '#42a5f5',
  '对练': '#e63946',
  '沙包': '#e9c46a'
};

async function api(url, opts = {}) {
  const res = await fetch(API + url, {
    headers: { 'Content-Type': 'application/json', ...opts.headers },
    ...opts
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: '请求失败' }));
    throw new Error(err.error || '请求失败');
  }
  return res.json();
}

function calcWeightClass(weight) {
  if (weight <= 52) return '蝇量级';
  if (weight <= 57) return '羽量级';
  if (weight <= 64) return '轻量级';
  if (weight <= 75) return '中量级';
  return '重量级';
}

function today() {
  return new Date().toISOString().split('T')[0];
}

function currentMonth() {
  const d = new Date();
  return d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0');
}

function openModal(id) {
  document.getElementById(id).classList.add('open');
}

function closeModal(id) {
  document.getElementById(id).classList.remove('open');
}

function closeModalOnOverlay(e, id) {
  if (e.target === e.currentTarget) closeModal(id);
}

function showToast(msg) {
  let t = document.createElement('div');
  t.className = 'toast';
  t.textContent = msg;
  t.style.cssText = 'position:fixed;top:24px;right:24px;background:#2a9d8f;color:#fff;padding:12px 24px;border-radius:8px;font-size:14px;font-weight:600;z-index:999;animation:fadeIn 0.2s ease;box-shadow:0 4px 16px rgba(0,0,0,0.3);';
  document.body.appendChild(t);
  setTimeout(() => { t.style.opacity = '0'; t.style.transition = 'opacity 0.3s'; }, 2000);
  setTimeout(() => t.remove(), 2400);
}

async function loadStudents(wc) {
  let url = '/students';
  if (wc) url += '?weight_class=' + encodeURIComponent(wc);
  allStudents = await api(url);
  renderStudents(allStudents);
}

function renderStudents(students) {
  const grid = document.getElementById('students-grid');
  if (!students.length) {
    grid.innerHTML = '<div class="empty-state"><div class="empty-state-icon">👤</div><div class="empty-state-text">暂无学员数据</div></div>';
    return;
  }
  grid.innerHTML = students.map(s => `
    <div class="student-card">
      <div class="card-header">
        <div class="card-name">${esc(s.nickname)}</div>
        <div class="card-actions">
          <button class="btn btn-sm btn-secondary" onclick="editStudent(${s.id})">编辑</button>
          <button class="btn btn-danger btn-sm" onclick="deleteStudent(${s.id})">删除</button>
        </div>
      </div>
      <span class="wc-badge wc-${s.weight_class}">${s.weight_class}</span>
      <div class="card-stats">
        <div class="card-stat">
          <div class="card-stat-value">${s.weight}<span class="unit">kg</span></div>
          <div class="card-stat-label">体重</div>
        </div>
        <div class="card-stat">
          <div class="card-stat-value">${s.age}<span class="unit">岁</span></div>
          <div class="card-stat-label">年龄</div>
        </div>
      </div>
      <div class="card-focus">训练重点：<strong>${focusMap[s.weight_class] || '—'}</strong></div>
    </div>
  `).join('');
}

function esc(s) {
  const d = document.createElement('div');
  d.textContent = s;
  return d.innerHTML;
}

function openStudentModal(student) {
  document.getElementById('student-id').value = student ? student.id : '';
  document.getElementById('student-nickname').value = student ? student.nickname : '';
  document.getElementById('student-weight').value = student ? student.weight : '';
  document.getElementById('student-age').value = student ? student.age : '';
  document.getElementById('student-modal-title').textContent = student ? '编辑学员' : '新增学员';
  updateWeightClassPreview();
  openModal('student-modal');
}

function updateWeightClassPreview() {
  const w = parseInt(document.getElementById('student-weight').value);
  const preview = document.getElementById('student-weight-class-preview');
  if (w > 0) {
    const wc = calcWeightClass(w);
    preview.innerHTML = `<span class="wc-badge wc-${wc}">${wc}</span>`;
  } else {
    preview.textContent = '—';
  }
}

async function editStudent(id) {
  const s = allStudents.find(x => x.id === id);
  if (s) openStudentModal(s);
}

async function saveStudent(e) {
  e.preventDefault();
  const id = document.getElementById('student-id').value;
  const data = {
    nickname: document.getElementById('student-nickname').value.trim(),
    weight: parseInt(document.getElementById('student-weight').value),
    age: parseInt(document.getElementById('student-age').value)
  };
  if (id) {
    await api('/students/' + id, { method: 'PUT', body: JSON.stringify(data) });
    showToast('学员信息已更新');
  } else {
    await api('/students', { method: 'POST', body: JSON.stringify(data) });
    showToast('学员已添加');
  }
  closeModal('student-modal');
  loadStudents(getCurrentFilter());
}

async function deleteStudent(id) {
  if (!confirm('确定要删除该学员吗？')) return;
  await api('/students/' + id, { method: 'DELETE' });
  showToast('学员已删除');
  loadStudents(getCurrentFilter());
}

function getCurrentFilter() {
  const active = document.querySelector('#weight-class-filters .filter-tag.active');
  return active ? active.dataset.wc : '';
}

async function loadTrainings() {
  const monthInput = document.getElementById('training-month-filter');
  const month = monthInput.value || currentMonth();
  monthInput.value = month;

  const trainings = await api('/trainings?month=' + month);
  renderTrainings(trainings);
  loadTrainingStats(month);
}

function renderTrainings(trainings) {
  const container = document.getElementById('trainings-list');
  if (!trainings.length) {
    container.innerHTML = '<div class="empty-state"><div class="empty-state-icon">🏋</div><div class="empty-state-text">该月暂无训练记录</div></div>';
    return;
  }
  container.innerHTML = `
    <table class="training-table">
      <thead>
        <tr><th>日期</th><th>学员</th><th>类型</th><th>时长</th><th>教练点评</th><th></th></tr>
      </thead>
      <tbody>
        ${trainings.map(t => `
          <tr>
            <td>${t.date}</td>
            <td>${esc(t.student_name)}</td>
            <td><span class="type-tag type-${t.type}">${t.type}</span></td>
            <td>${t.duration} 分钟</td>
            <td>${esc(t.coach_comment || '—')}</td>
            <td><button class="btn btn-danger btn-sm" onclick="deleteTraining(${t.id})">删除</button></td>
          </tr>
        `).join('')}
      </tbody>
    </table>`;
}

async function loadTrainingStats(month) {
  const stats = await api('/trainings/stats?month=' + month);
  renderStatsChart(stats);
  renderStatsSummary(stats);
}

function renderStatsChart(stats) {
  const canvas = document.getElementById('stats-chart');
  const ctx = canvas.getContext('2d');
  const dpr = window.devicePixelRatio || 1;
  canvas.width = 500 * dpr;
  canvas.height = 280 * dpr;
  canvas.style.width = '500px';
  canvas.style.height = '280px';
  ctx.scale(dpr, dpr);

  ctx.clearRect(0, 0, 500, 280);

  if (!stats.length) {
    ctx.fillStyle = '#666';
    ctx.font = '16px Source Sans 3';
    ctx.textAlign = 'center';
    ctx.fillText('暂无数据', 250, 140);
    return;
  }

  const types = ['体能', '技术', '对练', '沙包'];
  const data = types.map(t => {
    const s = stats.find(x => x.type === t);
    return s ? s.duration : 0;
  });
  const max = Math.max(...data, 1);

  const barW = 60;
  const gap = 30;
  const startX = (500 - types.length * (barW + gap) + gap) / 2;
  const baseY = 240;
  const chartH = 200;

  types.forEach((type, i) => {
    const x = startX + i * (barW + gap);
    const h = (data[i] / max) * chartH;
    const y = baseY - h;

    const grad = ctx.createLinearGradient(x, y, x, baseY);
    grad.addColorStop(0, typeColors[type]);
    grad.addColorStop(1, typeColors[type] + '33');
    ctx.fillStyle = grad;

    const r = 6;
    ctx.beginPath();
    ctx.moveTo(x + r, y);
    ctx.lineTo(x + barW - r, y);
    ctx.quadraticCurveTo(x + barW, y, x + barW, y + r);
    ctx.lineTo(x + barW, baseY);
    ctx.lineTo(x, baseY);
    ctx.lineTo(x, y + r);
    ctx.quadraticCurveTo(x, y, x + r, y);
    ctx.closePath();
    ctx.fill();

    ctx.fillStyle = '#f1faee';
    ctx.font = 'bold 18px Oswald';
    ctx.textAlign = 'center';
    if (data[i] > 0) {
      ctx.fillText(data[i] + '', x + barW / 2, y - 10);
    }

    ctx.fillStyle = '#a8a8a8';
    ctx.font = '13px Source Sans 3';
    ctx.fillText(type, x + barW / 2, baseY + 20);
  });

  ctx.strokeStyle = '#333';
  ctx.lineWidth = 1;
  ctx.beginPath();
  ctx.moveTo(startX - 10, baseY);
  ctx.lineTo(500 - startX + 10, baseY);
  ctx.stroke();
}

function renderStatsSummary(stats) {
  const container = document.getElementById('stats-summary');
  if (!stats.length) {
    container.innerHTML = '<div class="empty-state" style="padding:20px"><div class="empty-state-text">暂无统计</div></div>';
    return;
  }

  const totalDuration = stats.reduce((s, x) => s + x.duration, 0);
  const totalCount = stats.reduce((s, x) => s + x.count, 0);

  container.innerHTML = stats.map(s => `
    <div class="stat-item">
      <div class="stat-color" style="background:${typeColors[s.type]}"></div>
      <div class="stat-info">
        <div class="stat-type-name">${s.type}</div>
        <div class="stat-detail">${s.count} 次 · ${s.duration} 分钟 · 占比 ${Math.round(s.duration / totalDuration * 100)}%</div>
      </div>
    </div>
  `).join('') + `
    <div class="stat-item" style="margin-top:8px;border:1px solid var(--border);">
      <div class="stat-color" style="background:#f1faee"></div>
      <div class="stat-info">
        <div class="stat-type-name">总计</div>
        <div class="stat-detail">${totalCount} 次 · ${totalDuration} 分钟</div>
      </div>
    </div>`;
}

async function openTrainingModal() {
  await populateStudentSelects();
  document.getElementById('training-date').value = today();
  document.getElementById('training-duration').value = '';
  document.getElementById('training-comment').value = '';
  document.getElementById('training-type').value = '体能';
  openModal('training-modal');
}

async function saveTraining(e) {
  e.preventDefault();
  const data = {
    student_id: parseInt(document.getElementById('training-student').value),
    date: document.getElementById('training-date').value,
    type: document.getElementById('training-type').value,
    duration: parseInt(document.getElementById('training-duration').value),
    coach_comment: document.getElementById('training-comment').value.trim()
  };
  await api('/trainings', { method: 'POST', body: JSON.stringify(data) });
  closeModal('training-modal');
  showToast('训练记录已添加');
  loadTrainings();
}

async function deleteTraining(id) {
  if (!confirm('确定要删除该训练记录吗？')) return;
  await api('/trainings/' + id, { method: 'DELETE' });
  showToast('训练记录已删除');
  loadTrainings();
}

async function loadWeightData() {
  const sid = document.getElementById('weight-student-select').value;
  if (!sid) return;

  const records = await api('/weights?student_id=' + sid);
  renderWeightChart(records);
  renderWeightTimeline(records);
}

function renderWeightChart(records) {
  const canvas = document.getElementById('weight-chart');
  const ctx = canvas.getContext('2d');
  const dpr = window.devicePixelRatio || 1;
  canvas.width = 700 * dpr;
  canvas.height = 350 * dpr;
  canvas.style.width = '100%';
  canvas.style.maxWidth = '700px';
  canvas.style.height = '350px';
  ctx.scale(dpr, dpr);

  const W = 700, H = 350;
  ctx.clearRect(0, 0, W, H);

  if (records.length < 2) {
    ctx.fillStyle = '#666';
    ctx.font = '16px Source Sans 3';
    ctx.textAlign = 'center';
    ctx.fillText('至少需要2条称重记录才能绘制趋势图', W / 2, H / 2);
    return;
  }

  const weights = records.map(r => r.weight);
  const minW = Math.min(...weights) - 3;
  const maxW = Math.max(...weights) + 3;
  const range = Math.max(maxW - minW, 1);

  const padL = 60, padR = 30, padT = 30, padB = 50;
  const cW = W - padL - padR;
  const cH = H - padT - padB;

  ctx.strokeStyle = '#333';
  ctx.lineWidth = 1;
  ctx.beginPath();
  ctx.moveTo(padL, padT);
  ctx.lineTo(padL, H - padB);
  ctx.lineTo(W - padR, H - padB);
  ctx.stroke();

  const gridLines = 5;
  for (let i = 0; i <= gridLines; i++) {
    const y = padT + (cH / gridLines) * i;
    const val = Math.round(maxW - (range / gridLines) * i);
    ctx.strokeStyle = '#222';
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(padL, y);
    ctx.lineTo(W - padR, y);
    ctx.stroke();
    ctx.fillStyle = '#666';
    ctx.font = '12px Source Sans 3';
    ctx.textAlign = 'right';
    ctx.fillText(val + 'kg', padL - 8, y + 4);
  }

  const points = records.map((r, i) => ({
    x: padL + (cW / Math.max(records.length - 1, 1)) * i,
    y: padT + cH - ((r.weight - minW) / range) * cH
  }));

  const grad = ctx.createLinearGradient(0, padT, 0, H - padB);
  grad.addColorStop(0, 'rgba(230,57,70,0.3)');
  grad.addColorStop(1, 'rgba(230,57,70,0.02)');
  ctx.beginPath();
  ctx.moveTo(points[0].x, H - padB);
  points.forEach(p => ctx.lineTo(p.x, p.y));
  ctx.lineTo(points[points.length - 1].x, H - padB);
  ctx.closePath();
  ctx.fillStyle = grad;
  ctx.fill();

  ctx.beginPath();
  ctx.moveTo(points[0].x, points[0].y);
  for (let i = 1; i < points.length; i++) {
    const prev = points[i - 1];
    const cur = points[i];
    const cpx = (prev.x + cur.x) / 2;
    ctx.bezierCurveTo(cpx, prev.y, cpx, cur.y, cur.x, cur.y);
  }
  ctx.strokeStyle = '#e63946';
  ctx.lineWidth = 2.5;
  ctx.stroke();

  points.forEach((p, i) => {
    ctx.beginPath();
    ctx.arc(p.x, p.y, 5, 0, Math.PI * 2);
    ctx.fillStyle = '#e63946';
    ctx.fill();
    ctx.beginPath();
    ctx.arc(p.x, p.y, 3, 0, Math.PI * 2);
    ctx.fillStyle = '#1a1a1a';
    ctx.fill();
  });

  ctx.fillStyle = '#a8a8a8';
  ctx.font = '12px Source Sans 3';
  ctx.textAlign = 'center';
  const step = Math.max(1, Math.ceil(records.length / 10));
  records.forEach((r, i) => {
    if (i % step === 0 || i === records.length - 1) {
      const x = padL + (cW / Math.max(records.length - 1, 1)) * i;
      ctx.fillText(r.date.slice(5), x, H - padB + 20);
    }
  });
}

function renderWeightTimeline(records) {
  const container = document.getElementById('weight-records-list');
  if (!records.length) {
    container.innerHTML = '<div class="empty-state" style="padding:20px"><div class="empty-state-text">暂无称重记录</div></div>';
    return;
  }

  const sorted = [...records].reverse();
  container.innerHTML = sorted.map((r, i) => {
    let changeHtml = '';
    if (i < sorted.length - 1) {
      const diff = r.weight - sorted[i + 1].weight;
      if (diff !== 0) {
        const cls = diff < 0 ? 'change-down' : 'change-up';
        const sign = diff < 0 ? '' : '+';
        changeHtml = `<div class="timeline-change ${cls}">${sign}${diff} kg</div>`;
      }
    }
    return `
      <div class="timeline-item">
        <div class="timeline-dot"><div class="timeline-dot-inner"></div></div>
        <div class="timeline-info">
          <div class="timeline-date">${r.date}</div>
          <div class="timeline-value">${r.weight}<span class="unit">kg</span></div>
          ${changeHtml}
        </div>
      </div>`;
  }).join('');
}

async function openWeightModal() {
  await populateStudentSelects();
  document.getElementById('weight-date').value = today();
  document.getElementById('weight-value').value = '';
  openModal('weight-modal');
}

async function saveWeight(e) {
  e.preventDefault();
  const data = {
    student_id: parseInt(document.getElementById('weight-student').value),
    weight: parseInt(document.getElementById('weight-value').value),
    date: document.getElementById('weight-date').value
  };
  await api('/weights', { method: 'POST', body: JSON.stringify(data) });
  closeModal('weight-modal');
  showToast('称重记录已添加');
  await loadStudents(getCurrentFilter());
  const sel = document.getElementById('weight-student-select');
  if (sel.value) {
    sel.value = data.student_id;
    loadWeightData();
  }
}

async function populateStudentSelects() {
  if (!allStudents.length) {
    allStudents = await api('/students');
  }
  const options = '<option value="">-- 请选择 --</option>' +
    allStudents.map(s => `<option value="${s.id}">${esc(s.nickname)} (${s.weight}kg)</option>`).join('');
  document.getElementById('training-student').innerHTML = options;
  document.getElementById('weight-student').innerHTML = options;

  const weightSelect = document.getElementById('weight-student-select');
  weightSelect.innerHTML = options;
}

function initNavigation() {
  document.querySelectorAll('.nav-link').forEach(link => {
    link.addEventListener('click', (e) => {
      e.preventDefault();
      document.querySelectorAll('.nav-link').forEach(l => l.classList.remove('active'));
      link.classList.add('active');
      document.querySelectorAll('.page').forEach(p => p.classList.remove('active'));
      const page = link.dataset.page;
      document.getElementById('page-' + page).classList.add('active');
      if (page === 'trainings') loadTrainings();
      if (page === 'weights') populateStudentSelects();
    });
  });
}

function initFilters() {
  document.querySelectorAll('#weight-class-filters .filter-tag').forEach(btn => {
    btn.addEventListener('click', () => {
      document.querySelectorAll('#weight-class-filters .filter-tag').forEach(b => b.classList.remove('active'));
      btn.classList.add('active');
      loadStudents(btn.dataset.wc);
    });
  });
}

function initWeightPreview() {
  document.getElementById('student-weight').addEventListener('input', updateWeightClassPreview);
}

async function init() {
  initNavigation();
  initFilters();
  initWeightPreview();

  await loadStudents();
  document.getElementById('training-month-filter').value = currentMonth();
}

document.addEventListener('DOMContentLoaded', init);
