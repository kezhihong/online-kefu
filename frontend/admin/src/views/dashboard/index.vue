<template>
  <div class="dashboard">
    <el-row :gutter="20" class="stats-row">
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card stat-card--blue">
          <div class="stat-card__inner">
            <div class="stat-card__icon">
              <el-icon :size="24"><UserFilled /></el-icon>
            </div>
            <div class="stat-card__label">管理员总数</div>
            <div class="stat-card__value">{{ stats.admin_count }}</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card stat-card--green">
          <div class="stat-card__inner">
            <div class="stat-card__icon">
              <el-icon :size="24"><Avatar /></el-icon>
            </div>
            <div class="stat-card__label">坐席总数</div>
            <div class="stat-card__value">{{ stats.staff_count }}</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card stat-card--teal">
          <div class="stat-card__inner">
            <div class="stat-card__icon">
              <el-icon :size="24"><Monitor /></el-icon>
            </div>
            <div class="stat-card__label">在线坐席</div>
            <div class="stat-card__value">{{ stats.online_staff_count }}</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card stat-card--status">
          <div class="stat-card__inner">
            <div class="stat-card__icon">
              <el-icon :size="24"><Setting /></el-icon>
            </div>
            <div class="stat-card__label">系统状态</div>
            <el-tag :type="stats.system_enabled ? 'success' : 'danger'" size="large" class="stat-card__tag">
              {{ stats.system_enabled ? '已开启' : '已关闭' }}
            </el-tag>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-card class="shortcut-card">
      <template #header>
        <span class="shortcut-title">快捷操作</span>
      </template>
      <el-row :gutter="16">
        <el-col :span="4">
          <el-button type="primary" @click="$router.push('/system/menu')">菜单管理</el-button>
        </el-col>
        <el-col :span="4">
          <el-button type="primary" @click="$router.push('/system/admin')">管理员管理</el-button>
        </el-col>
        <el-col :span="4">
          <el-button type="primary" @click="$router.push('/agent/list')">坐席管理</el-button>
        </el-col>
        <el-col :span="4">
          <el-button type="success" @click="$router.push('/content/announce')">发布公告</el-button>
        </el-col>
        <el-col :span="4">
          <el-button type="warning" @click="$router.push('/work-order/list')">工单管理</el-button>
        </el-col>
        <el-col :span="4">
          <el-button type="info" @click="$router.push('/system/config')">系统配置</el-button>
        </el-col>
      </el-row>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { UserFilled, Avatar, Monitor, Setting } from '@element-plus/icons-vue'
import api from '@/api'

const stats = ref({ admin_count: 0, staff_count: 0, online_staff_count: 0, system_enabled: 0 })

onMounted(async () => {
  const res = await api.get('/dashboard/stats')
  if (res.code === 0) stats.value = res.data
})
</script>

<style scoped>
.dashboard {
  max-width: 1400px;
}

.stats-row {
  margin-bottom: 20px;
}

.stat-card {
  border-radius: var(--radius-lg);
  transition: transform 0.2s, box-shadow 0.2s;
}

.stat-card:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-card);
}

.stat-card__inner {
  text-align: center;
}

.stat-card__icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  border-radius: 12px;
  margin-bottom: 12px;
}

.stat-card__label {
  font-size: 14px;
  color: var(--text-secondary);
  margin-bottom: 4px;
}

.stat-card__value {
  font-size: 36px;
  font-weight: 700;
  letter-spacing: -1px;
}

.stat-card--blue .stat-card__icon {
  background: var(--color-primary-bg);
  color: var(--color-primary);
}
.stat-card--blue .stat-card__value {
  color: var(--color-primary);
}

.stat-card--green .stat-card__icon {
  background: #edf7ee;
  color: var(--color-success);
}
.stat-card--green .stat-card__value {
  color: var(--color-success);
}

.stat-card--teal .stat-card__icon {
  background: #eef6f5;
  color: #3CB0A8;
}
.stat-card--teal .stat-card__value {
  color: #3CB0A8;
}

.stat-card--status .stat-card__icon {
  background: var(--color-primary-bg);
  color: var(--color-primary);
}

.stat-card__tag {
  margin-top: 10px;
}

.shortcut-card {
  border-radius: var(--radius-lg);
}

.shortcut-title {
  font-weight: 600;
  font-size: 15px;
}
</style>
