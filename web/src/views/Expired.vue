<template>
  <div class="expired">
    <el-card>
      <template #header>
        <span>即将到期的通知书</span>
      </template>
      <el-table :data="expiredNotices" stripe>
        <el-table-column prop="tongzhisbh" label="通知书编号" />
        <el-table-column prop="tongzhismc" label="通知书名称" />
        <el-table-column prop="famingmc" label="发明名称" />
        <el-table-column prop="fawenrq" label="发文日期" />
        <el-table-column prop="daysLeft" label="剩余天数" width="100">
          <template #default="{ row }">
            <el-tag :type="row.daysLeft <= 3 ? 'danger' : 'warning'">
              {{ row.daysLeft }}天
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="100">
          <template #default="{ row }">
            <el-button type="text" @click="viewDetail(row)">查看</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { noticeApi } from '@/services/api'

const router = useRouter()
const expiredNotices = ref([])

const getExpiredNotices = async () => {
  try {
    const response = await noticeApi.getExpiredNotices()
    expiredNotices.value = response.data || response.items || []
  } catch (error) {
    console.error('获取即将到期通知书失败:', error)
  }
}

const viewDetail = (row) => {
  router.push(`/notice/${row.id}`)
}

onMounted(() => {
  getExpiredNotices()
})
</script> 