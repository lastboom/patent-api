<template>
  <div class="security">
    <el-row :gutter="20">
      <el-col :span="12">
        <el-card>
          <template #header>
            <span>安全状态</span>
          </template>
          <div class="security-status">
            <div class="status-item">
              <span>安全模块：</span>
              <el-tag :type="securityStatus.enabled ? 'success' : 'danger'">
                {{ securityStatus.enabled ? '已启用' : '已禁用' }}
              </el-tag>
            </div>
            <div class="status-item">
              <span>加密状态：</span>
              <el-tag :type="securityStatus.encrypted ? 'success' : 'info'">
                {{ securityStatus.encrypted ? '已加密' : '未加密' }}
              </el-tag>
            </div>
            <div class="status-item">
              <span>设备认证：</span>
              <el-tag :type="securityStatus.deviceVerified ? 'success' : 'warning'">
                {{ securityStatus.deviceVerified ? '已认证' : '未认证' }}
              </el-tag>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="12">
        <el-card>
          <template #header>
            <span>安全操作</span>
          </template>
          <div class="security-actions">
            <el-button type="primary" @click="refreshKey">刷新密钥</el-button>
            <el-button type="success" @click="encryptFiles">加密文件</el-button>
            <el-button type="warning" @click="decryptFiles">解密文件</el-button>
            <el-button type="info" @click="securityCheck">安全检查</el-button>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { securityApi } from '@/services/api'

const securityStatus = ref({
  enabled: false,
  encrypted: false,
  deviceVerified: false
})

const getSecurityStatus = async () => {
  try {
    const response = await securityApi.getSecurityStatus()
    securityStatus.value = response.data || response
  } catch (error) {
    console.error('获取安全状态失败:', error)
  }
}

const refreshKey = async () => {
  try {
    await securityApi.refreshKey()
    ElMessage.success('密钥刷新成功')
    getSecurityStatus()
  } catch (error) {
    ElMessage.error('密钥刷新失败')
  }
}

const encryptFiles = async () => {
  try {
    await securityApi.encryptFiles({})
    ElMessage.success('文件加密成功')
    getSecurityStatus()
  } catch (error) {
    ElMessage.error('文件加密失败')
  }
}

const decryptFiles = async () => {
  try {
    await securityApi.decryptFiles({})
    ElMessage.success('文件解密成功')
    getSecurityStatus()
  } catch (error) {
    ElMessage.error('文件解密失败')
  }
}

const securityCheck = async () => {
  try {
    await securityApi.secureHealthCheck()
    ElMessage.success('安全检查通过')
  } catch (error) {
    ElMessage.error('安全检查失败')
  }
}

onMounted(() => {
  getSecurityStatus()
})
</script>

<style scoped>
.security-status {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.status-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.security-actions {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
</style> 