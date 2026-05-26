<template>
  <div>
    <el-row :gutter="20" style="margin-bottom: 20px;">
      <el-col :span="6">
        <el-card shadow="hover">
          <div style="text-align: center;">
            <div style="font-size: 14px; color: #909399;">管理员总数</div>
            <div style="font-size: 32px; font-weight: bold; color: #409eff; margin: 10px 0;">{{ stats.admin_count }}</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover">
          <div style="text-align: center;">
            <div style="font-size: 14px; color: #909399;">坐席总数</div>
            <div style="font-size: 32px; font-weight: bold; color: #67c23a; margin: 10px 0;">{{ stats.staff_count }}</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover">
          <div style="text-align: center;">
            <div style="font-size: 14px; color: #909399;">在线坐席</div>
            <div style="font-size: 32px; font-weight: bold; color: #e6a23c; margin: 10px 0;">{{ stats.online_staff_count }}</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover">
          <div style="text-align: center;">
            <div style="font-size: 14px; color: #909399;">系统状态</div>
            <el-tag :type="stats.system_enabled ? 'success' : 'danger'" size="large" style="margin-top: 10px;">
              {{ stats.system_enabled ? '已开启' : '已关闭' }}
            </el-tag>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-card>
      <template #header>快捷操作</template>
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
import api from '@/api'

const stats = ref({ admin_count: 0, staff_count: 0, online_staff_count: 0, system_enabled: 0 })

onMounted(async () => {
  const res = await api.get('/dashboard/stats')
  if (res.code === 0) stats.value = res.data
})
</script>
