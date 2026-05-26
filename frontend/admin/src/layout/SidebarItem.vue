<template>
  <template v-if="item.hidden === 1 || item.status !== 1" />
  <el-sub-menu v-else-if="item.type === 1 && item.children && item.children.filter(c => c.hidden !== 1 && c.status === 1).length > 0" :index="item.path || String(item.id)">
    <template #title>
      <el-icon><component :is="getIcon(item.icon)" /></el-icon>
      <span>{{ item.name }}</span>
    </template>
    <SidebarItem v-for="child in item.children" :key="child.id" :item="child" />
  </el-sub-menu>
  <el-menu-item v-else-if="item.type === 2 && item.path" :index="item.path">
    <el-icon><component :is="getIcon(item.icon)" /></el-icon>
    <span>{{ item.name }}</span>
  </el-menu-item>
</template>

<script setup>
import {
  DataBoard, Setting, Menu, UserFilled, Avatar, Document, Operation,
  User, List, Collection, Bell, PriceTag, ChatLineSquare, Tickets,
  Fold, Expand, ArrowDown, Monitor, Goods, Reading, Postcard, Management,
  Folder, Tools, Promotion, Platform, Service, Connection, Grid, Files, Notebook
} from '@element-plus/icons-vue'

const icons = {
  DataBoard, Setting, Menu, UserFilled, Avatar, Document, Operation,
  User, List, Collection, Bell, PriceTag, ChatLineSquare, Tickets,
  Fold, Expand, ArrowDown, Monitor, Goods, Reading, Postcard, Management,
  Folder, Tools, Promotion, Platform, Service, Connection, Grid, Files, Notebook
}

defineProps({
  item: { type: Object, required: true }
})

function getIcon(name) {
  return icons[name] || Menu
}
</script>
