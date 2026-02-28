<template>
  <div class="products-view">
    <div class="header">
      <h1>产品管理</h1>
      <button @click="showCreateForm = true" class="btn-primary">创建产品</button>
    </div>

    <div v-if="showCreateForm" class="modal">
      <div class="modal-content">
        <h2>{{ editingProduct ? '编辑产品' : '创建产品' }}</h2>
        <form @submit.prevent="handleSubmit">
          <div class="form-group">
            <label>产品名称 *</label>
            <input v-model="formData.name" required />
          </div>
          <div class="form-group">
            <label>产品类型 *</label>
            <select v-model="formData.product_type" required>
              <option value="sensor">传感器</option>
              <option value="actuator">执行器</option>
              <option value="gateway">网关</option>
              <option value="controller">控制器</option>
            </select>
          </div>
          <div class="form-group">
            <label>Product Key</label>
            <div class="input-with-btn">
              <input v-model="formData.product_key" placeholder="点击按钮生成" readonly />
              <button type="button" @click="generateProductKey" class="btn-generate">生成</button>
            </div>
          </div>
          <div class="form-group">
            <label>制造商</label>
            <input v-model="formData.manufacturer" />
          </div>
          <div class="form-group">
            <label>型号</label>
            <input v-model="formData.model" />
          </div>
          <div class="form-group">
            <label>描述</label>
            <textarea v-model="formData.description"></textarea>
          </div>
          <div class="form-actions">
            <button type="submit" class="btn-primary">{{ editingProduct ? '更新' : '创建' }}</button>
            <button type="button" @click="cancelForm" class="btn-secondary">取消</button>
          </div>
        </form>
      </div>
    </div>

    <div class="filters">
      <select v-model="filterType" @change="loadProducts">
        <option value="">所有类型</option>
        <option value="sensor">传感器</option>
        <option value="actuator">执行器</option>
        <option value="gateway">网关</option>
        <option value="controller">控制器</option>
      </select>
    </div>

    <div v-if="products.length === 0" class="empty-state">
      暂无产品数据
    </div>

    <div v-else class="products-grid">
      <div v-for="product in products" :key="product.id" class="product-card">
        <div class="card-header">
          <h3>{{ product.name }}</h3>
          <span :class="['status-badge', product.enabled ? 'enabled' : 'disabled']">
            {{ product.enabled ? '已启用' : '已禁用' }}
          </span>
        </div>
        <div class="card-body">
          <p><strong>类型:</strong> {{ getProductTypeLabel(product.product_type) }}</p>
          <p><strong>Product Key:</strong> {{ product.product_key || '-' }}</p>
          <p><strong>制造商:</strong> {{ product.manufacturer || '-' }}</p>
          <p><strong>型号:</strong> {{ product.model || '-' }}</p>
          <p><strong>描述:</strong> {{ product.description || '-' }}</p>
        </div>
        <div class="card-actions">
          <button @click="toggleEnabled(product)" :class="product.enabled ? 'btn-warning' : 'btn-success'">
            {{ product.enabled ? '禁用' : '启用' }}
          </button>
          <button @click="editProduct(product)" class="btn-secondary">编辑</button>
          <button @click="deleteProduct(product.id)" class="btn-danger">删除</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { productApi, type Product } from '../api/iot'

const products = ref<Product[]>([])
const showCreateForm = ref(false)
const editingProduct = ref<Product | null>(null)
const filterType = ref('')

const formData = ref({
  name: '',
  product_type: 'sensor',
  product_key: '',
  description: '',
  manufacturer: '',
  model: ''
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

const getProductTypeLabel = (type: string) => {
  const labels: Record<string, string> = {
    sensor: '传感器',
    actuator: '执行器',
    gateway: '网关',
    controller: '控制器'
  }
  return labels[type] || type
}

const loadProducts = async () => {
  try {
    products.value = await productApi.list(filterType.value || undefined)
  } catch (error) {
    console.error('Failed to load products:', error)
    alert('加载产品列表失败')
  }
}

const handleSubmit = async () => {
  try {
    if (editingProduct.value) {
      await productApi.update(editingProduct.value.id, formData.value)
    } else {
      await productApi.create(formData.value)
    }
    await loadProducts()
    cancelForm()
  } catch (error) {
    console.error('Failed to save product:', error)
    alert('保存产品失败')
  }
}

const editProduct = (product: Product) => {
  editingProduct.value = product
  formData.value = {
    name: product.name,
    product_type: product.product_type,
    product_key: product.product_key || '',
    description: product.description,
    manufacturer: product.manufacturer,
    model: product.model
  }
  showCreateForm.value = true
}

const deleteProduct = async (id: string) => {
  if (!confirm('确定要删除这个产品吗？')) return
  
  try {
    await productApi.delete(id)
    await loadProducts()
  } catch (error) {
    console.error('Failed to delete product:', error)
    alert('删除产品失败')
  }
}

const toggleEnabled = async (product: Product) => {
  try {
    await productApi.enable(product.id, !product.enabled)
    await loadProducts()
  } catch (error) {
    console.error('Failed to toggle product:', error)
    alert('操作失败')
  }
}

const cancelForm = () => {
  showCreateForm.value = false
  editingProduct.value = null
  formData.value = {
    name: '',
    product_type: 'sensor',
    product_key: '',
    description: '',
    manufacturer: '',
    model: ''
  }
}

onMounted(() => {
  loadProducts()
})
</script>

<style scoped>
.products-view {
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
  margin-bottom: 20px;
}

.filters select {
  padding: 8px 12px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 14px;
}

.empty-state {
  text-align: center;
  padding: 60px 20px;
  background: #f5f5f5;
  border-radius: 8px;
  color: #999;
}

.products-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(350px, 1fr));
  gap: 20px;
}

.product-card {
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

.status-badge.enabled {
  background: #d4edda;
  color: #155724;
}

.status-badge.disabled {
  background: #f8d7da;
  color: #721c24;
}

.card-body {
  padding: 20px;
}

.card-body p {
  margin: 8px 0;
  color: #666;
}

.card-actions {
  display: flex;
  gap: 10px;
  padding: 15px 20px;
  border-top: 1px solid #e0e0e0;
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
}

.modal-content h2 {
  margin-top: 0;
  margin-bottom: 20px;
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
  padding: 10px 20px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
}

.btn-secondary:hover {
  background: #5a6268;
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
