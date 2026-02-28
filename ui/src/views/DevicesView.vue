<template>
  <div class="devices-view">
    <div class="header">
      <h1>设备管理</h1>
      <button @click="openCreateForm" class="btn-primary">创建设备</button>
    </div>

    <div v-if="showCreateForm" class="modal">
      <div class="modal-content">
        <h2>{{ editingDevice ? '编辑设备' : '创建设备' }}</h2>
        <form @submit.prevent="handleSubmit">
          <div class="form-group">
            <label>设备名称 *</label>
            <input v-model="formData.name" required />
          </div>
          <div class="form-group">
            <label>设备类型 *</label>
            <select v-model="formData.device_type" required>
              <option value="sensor">传感器</option>
              <option value="actuator">执行器</option>
              <option value="gateway">网关</option>
            </select>
          </div>
          <div class="form-group">
            <label>关联产品</label>
            <select v-model="formData.product_id" @change="onProductChange">
              <option value="">无</option>
              <option v-for="product in products" :key="product.id" :value="product.id">
                {{ product.name }}
              </option>
            </select>
          </div>
          <div class="form-group">
            <label>Product Key</label>
            <div class="input-with-btn">
              <input v-model="formData.product_key" placeholder="选择产品自动填入" readonly />
              <button type="button" @click="generateProductKey" class="btn-generate">生成</button>
            </div>
          </div>
          <div class="form-group">
            <label>Device Key</label>
            <div class="input-with-btn">
              <input v-model="formData.device_key" placeholder="点击按钮生成" readonly />
              <button type="button" @click="generateDeviceKey" class="btn-generate">生成</button>
            </div>
          </div>
          <div class="form-group">
            <label>描述</label>
            <textarea v-model="formData.description"></textarea>
          </div>
          <div class="form-actions">
            <button type="submit" class="btn-primary">{{ editingDevice ? '更新' : '创建' }}</button>
            <button type="button" @click="cancelForm" class="btn-secondary">取消</button>
          </div>
        </form>
      </div>
    </div>

    <div v-if="showDataModal" class="modal">
      <div class="modal-content large">
        <h2>设备数据 - {{ selectedDevice?.name }}</h2>
        <button @click="showDataModal = false" class="close-btn">×</button>
        <div v-if="deviceData.length === 0" class="empty-state">
          暂无数据
        </div>
        <div v-else class="data-list">
          <div v-for="data in deviceData" :key="data.id" class="data-item">
            <div class="data-header">
              <span class="data-time">{{ formatTime(data.timestamp) }}</span>
              <span class="data-type">{{ data.data_type }}</span>
            </div>
            <pre class="data-payload">{{ JSON.stringify(data.payload, null, 2) }}</pre>
          </div>
        </div>
      </div>
    </div>

    <div class="filters">
      <select v-model="filterDeviceType" @change="loadDevices">
        <option value="">所有类型</option>
        <option value="sensor">传感器</option>
        <option value="actuator">执行器</option>
        <option value="gateway">网关</option>
      </select>
      <select v-model="filterStatus" @change="loadDevices">
        <option value="">所有状态</option>
        <option value="online">在线</option>
        <option value="offline">离线</option>
      </select>
      <select v-model="filterProduct" @change="loadDevices">
        <option value="">所有产品</option>
        <option v-for="product in products" :key="product.id" :value="product.id">
          {{ product.name }}
        </option>
      </select>
    </div>

    <div v-if="devices.length === 0" class="empty-state">
      暂无设备数据
    </div>

    <div v-else class="devices-grid">
      <div v-for="device in devices" :key="device.id" class="device-card">
        <div class="card-header">
          <h3>{{ device.name }}</h3>
          <span :class="['status-badge', device.status]">
            {{ device.status === 'online' ? '在线' : '离线' }}
          </span>
        </div>
        <div class="card-body">
          <p><strong>类型:</strong> {{ getDeviceTypeLabel(device.device_type) }}</p>
          <p><strong>Product Key:</strong> {{ device.product_key || '-' }}</p>
          <p><strong>Device Key:</strong> {{ device.device_key || '-' }}</p>
          <p><strong>状态:</strong> {{ device.enabled ? '已启用' : '已禁用' }}</p>
        </div>
        <div class="card-actions">
          <button @click="viewData(device)" class="btn-info">查看数据</button>
          <button @click="toggleEnabled(device)" :class="device.enabled ? 'btn-warning' : 'btn-success'">
            {{ device.enabled ? '禁用' : '启用' }}
          </button>
          <button @click="editDevice(device)" class="btn-secondary">编辑</button>
          <button @click="deleteDevice(device.id)" class="btn-danger">删除</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { deviceApi, productApi, type Device, type Product, type DeviceData } from '../api/iot'

const devices = ref<Device[]>([])
const products = ref<Product[]>([])
const deviceData = ref<DeviceData[]>([])
const selectedDevice = ref<Device | null>(null)
const showCreateForm = ref(false)
const showDataModal = ref(false)
const editingDevice = ref<Device | null>(null)
const filterDeviceType = ref('')
const filterStatus = ref('')
const filterProduct = ref('')

const formData = ref({
  name: '',
  device_type: 'sensor',
  description: '',
  product_id: '',
  product_key: '',
  device_key: ''
})

const generateRandomKey = (): string => {
  const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789'
  let result = ''
  for (let i = 0; i < 10; i++) {
    result += chars.charAt(Math.floor(Math.random() * chars.length))
  }
  return result
}

const generateProductKey = () => {
  formData.value.product_key = generateRandomKey()
}

const generateDeviceKey = () => {
  formData.value.device_key = generateRandomKey()
}

const onProductChange = () => {
  if (formData.value.product_id) {
    const product = products.value.find(p => p.id === formData.value.product_id)
    if (product && product.product_key) {
      formData.value.product_key = product.product_key
    }
  }
}

const openCreateForm = () => {
  cancelForm()
  generateDeviceKey()
  showCreateForm.value = true
}

const getDeviceTypeLabel = (type: string) => {
  const labels: Record<string, string> = {
    sensor: '传感器',
    actuator: '执行器',
    gateway: '网关'
  }
  return labels[type] || type
}

const formatTime = (timestamp: number) => {
  return new Date(timestamp * 1000).toLocaleString('zh-CN')
}

const loadProducts = async () => {
  try {
    products.value = await productApi.list()
  } catch (error) {
    console.error('Failed to load products:', error)
  }
}

const loadDevices = async () => {
  try {
    devices.value = await deviceApi.list({
      device_type: filterDeviceType.value || undefined,
      status: filterStatus.value || undefined,
      product_id: filterProduct.value || undefined
    })
  } catch (error) {
    console.error('Failed to load devices:', error)
    alert('加载设备列表失败')
  }
}

const handleSubmit = async () => {
  try {
    if (editingDevice.value) {
      await deviceApi.update(editingDevice.value.id, formData.value)
    } else {
      await deviceApi.create(formData.value)
    }
    await loadDevices()
    cancelForm()
  } catch (error) {
    console.error('Failed to save device:', error)
    alert('保存设备失败')
  }
}

const editDevice = (device: Device) => {
  editingDevice.value = device
  formData.value = {
    name: device.name,
    device_type: device.device_type,
    description: device.description,
    product_id: device.product_id,
    product_key: device.product_key,
    device_key: device.device_key
  }
  showCreateForm.value = true
}

const deleteDevice = async (id: string) => {
  if (!confirm('确定要删除这个设备吗？')) return
  
  try {
    await deviceApi.delete(id)
    await loadDevices()
  } catch (error) {
    console.error('Failed to delete device:', error)
    alert('删除设备失败')
  }
}

const toggleEnabled = async (device: Device) => {
  try {
    await deviceApi.enable(device.id, !device.enabled)
    await loadDevices()
  } catch (error) {
    console.error('Failed to toggle device:', error)
    alert('操作失败')
  }
}

const viewData = async (device: Device) => {
  try {
    selectedDevice.value = device
    deviceData.value = await deviceApi.getData(device.id, 50)
    showDataModal.value = true
  } catch (error) {
    console.error('Failed to load device data:', error)
    alert('加载设备数据失败')
  }
}

const cancelForm = () => {
  showCreateForm.value = false
  editingDevice.value = null
  formData.value = {
    name: '',
    device_type: 'sensor',
    description: '',
    product_id: '',
    product_key: '',
    device_key: ''
  }
}

onMounted(() => {
  loadProducts()
  loadDevices()
})
</script>

<style scoped>
.devices-view {
  max-width: 1400px;
  margin: 0 auto;
  padding: 20px;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 30px;
}

.header h1 {
  margin: 0;
  color: #333;
}

.filters {
  display: flex;
  gap: 15px;
  margin-bottom: 20px;
}

.filters select {
  padding: 8px 12px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 14px;
  min-width: 150px;
}

.empty-state {
  text-align: center;
  padding: 60px 20px;
  background: #f5f5f5;
  border-radius: 8px;
  color: #999;
}

.devices-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(350px, 1fr));
  gap: 20px;
}

.device-card {
  background: white;
  border: 1px solid #e0e0e0;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 15px 20px;
  background: #f8f9fa;
  border-bottom: 1px solid #e0e0e0;
}

.card-header h3 {
  margin: 0;
  color: #333;
}

.status-badge {
  padding: 4px 12px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 500;
}

.status-badge.online {
  background: #d4edda;
  color: #155724;
}

.status-badge.offline {
  background: #f8d7da;
  color: #721c24;
}

.card-body {
  padding: 20px;
}

.card-body p {
  margin: 8px 0;
  color: #666;
  font-size: 14px;
}

.card-actions {
  display: flex;
  gap: 8px;
  padding: 15px 20px;
  border-top: 1px solid #e0e0e0;
  flex-wrap: wrap;
}

.modal {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal-content {
  background: white;
  padding: 30px;
  border-radius: 8px;
  width: 90%;
  max-width: 500px;
  max-height: 90vh;
  overflow-y: auto;
  position: relative;
}

.modal-content.large {
  max-width: 800px;
}

.modal-content h2 {
  margin-top: 0;
  margin-bottom: 20px;
}

.close-btn {
  position: absolute;
  top: 15px;
  right: 15px;
  background: none;
  border: none;
  font-size: 28px;
  cursor: pointer;
  color: #999;
  line-height: 1;
}

.close-btn:hover {
  color: #333;
}

.form-group {
  margin-bottom: 15px;
}

.form-group label {
  display: block;
  margin-bottom: 5px;
  font-weight: 500;
  color: #555;
}

.form-group input,
.form-group select,
.form-group textarea {
  width: 100%;
  padding: 8px 12px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 14px;
}

.form-group textarea {
  min-height: 80px;
  resize: vertical;
}

.input-with-btn {
  display: flex;
  gap: 8px;
}

.input-with-btn input {
  flex: 1;
  background: #f5f5f5;
}

.btn-generate {
  padding: 8px 16px;
  background: #17a2b8;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
  white-space: nowrap;
}

.btn-generate:hover {
  background: #138496;
}

.form-actions {
  display: flex;
  gap: 10px;
  margin-top: 20px;
}

.data-list {
  max-height: 500px;
  overflow-y: auto;
}

.data-item {
  border: 1px solid #e0e0e0;
  border-radius: 4px;
  margin-bottom: 15px;
  overflow: hidden;
}

.data-header {
  display: flex;
  justify-content: space-between;
  padding: 10px 15px;
  background: #f8f9fa;
  border-bottom: 1px solid #e0e0e0;
}

.data-time {
  color: #666;
  font-size: 13px;
}

.data-type {
  background: #007bff;
  color: white;
  padding: 2px 8px;
  border-radius: 3px;
  font-size: 12px;
}

.data-payload {
  margin: 0;
  padding: 15px;
  background: #f8f9fa;
  font-size: 13px;
  overflow-x: auto;
}

.btn-primary {
  background: #007bff;
  color: white;
  padding: 10px 20px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
}

.btn-primary:hover {
  background: #0056b3;
}

.btn-secondary {
  background: #6c757d;
  color: white;
  padding: 8px 16px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
}

.btn-secondary:hover {
  background: #5a6268;
}

.btn-info {
  background: #17a2b8;
  color: white;
  padding: 8px 16px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
}

.btn-info:hover {
  background: #138496;
}

.btn-success {
  background: #28a745;
  color: white;
  padding: 8px 16px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
}

.btn-success:hover {
  background: #218838;
}

.btn-warning {
  background: #ffc107;
  color: #212529;
  padding: 8px 16px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
}

.btn-warning:hover {
  background: #e0a800;
}

.btn-danger {
  background: #dc3545;
  color: white;
  padding: 8px 16px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
}

.btn-danger:hover {
  background: #c82333;
}
</style>
