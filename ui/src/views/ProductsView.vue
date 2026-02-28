<template>
  <div>
    <n-space justify="space-between" align="center" style="margin-bottom: 16px;">
      <n-h2>产品管理</n-h2>
      <n-button type="primary" @click="openCreateForm">
        <template #icon>
          <n-icon><plus-outlined /></n-icon>
        </template>
        创建产品
      </n-button>
    </n-space>

    <n-space style="margin-bottom: 16px;">
      <n-select
        v-model:value="filterType"
        :options="typeOptions"
        placeholder="选择产品类型"
        clearable
        style="width: 200px;"
        @update:value="loadProducts"
      />
    </n-space>

    <n-data-table
      :columns="columns"
      :data="products"
      :loading="loading"
      :row-key="row => row.id"
    />

    <n-modal
      v-model:show="showCreateForm"
      preset="dialog"
      :title="editingProduct ? '编辑产品' : '创建产品'"
      positive-text="提交"
      negative-text="取消"
      :positive-button-props="{ type: 'primary' }"
      @positive-click="handleSubmit"
      @negative-click="cancelForm"
    >
      <n-form ref="formRef" :model="formData" :rules="rules" label-placement="left" label-width="100">
        <n-form-item path="name" label="产品名称">
          <n-input v-model:value="formData.name" placeholder="请输入产品名称" />
        </n-form-item>
        <n-form-item path="product_type" label="产品类型">
          <n-select v-model:value="formData.product_type" :options="typeOptions" placeholder="请选择产品类型" />
        </n-form-item>
        <n-form-item path="product_key" label="Product Key">
          <n-input-group>
            <n-input v-model:value="formData.product_key" placeholder="点击按钮生成" readonly />
            <n-button type="primary" @click="generateProductKey">生成</n-button>
          </n-input-group>
        </n-form-item>
        <n-form-item path="manufacturer" label="制造商">
          <n-input v-model:value="formData.manufacturer" placeholder="请输入制造商" />
        </n-form-item>
        <n-form-item path="model" label="型号">
          <n-input v-model:value="formData.model" placeholder="请输入型号" />
        </n-form-item>
        <n-form-item path="description" label="描述">
          <n-input
            v-model:value="formData.description"
            type="textarea"
            placeholder="请输入描述"
            :autosize="{ minRows: 3, maxRows: 5 }"
          />
        </n-form-item>
      </n-form>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { h, ref, onMounted } from 'vue'
import { NButton, NSpace, NTag, NPopconfirm } from 'naive-ui'
import { productApi, type Product } from '../api/iot'

const loading = ref(false)
const products = ref<Product[]>([])
const showCreateForm = ref(false)
const editingProduct = ref<Product | null>(null)
const filterType = ref<string | null>(null)

const formRef = ref()
const formData = ref({
  name: '',
  product_type: 'sensor',
  product_key: '',
  description: '',
  manufacturer: '',
  model: ''
})

const rules = {
  name: { required: true, message: '请输入产品名称', trigger: 'blur' },
  product_type: { required: true, message: '请选择产品类型', trigger: 'change' }
}

const typeOptions = [
  { label: '传感器', value: 'sensor' },
  { label: '执行器', value: 'actuator' },
  { label: '网关', value: 'gateway' },
  { label: '控制器', value: 'controller' }
]

const getProductTypeLabel = (type: string) => {
  const item = typeOptions.find(opt => opt.value === type)
  return item?.label || type
}

const columns = [
  {
    title: '产品名称',
    key: 'name'
  },
  {
    title: '产品类型',
    key: 'product_type',
    render(row: Product) {
      return getProductTypeLabel(row.product_type)
    }
  },
  {
    title: 'Product Key',
    key: 'product_key',
    render(row: Product) {
      return row.product_key || '-'
    }
  },
  {
    title: '制造商',
    key: 'manufacturer',
    render(row: Product) {
      return row.manufacturer || '-'
    }
  },
  {
    title: '型号',
    key: 'model',
    render(row: Product) {
      return row.model || '-'
    }
  },
  {
    title: '状态',
    key: 'enabled',
    render(row: Product) {
      return h(NTag, {
        type: row.enabled ? 'success' : 'error'
      }, { default: () => row.enabled ? '已启用' : '已禁用' })
    }
  },
  {
    title: '操作',
    key: 'actions',
    width: 200,
    render(row: Product) {
      return h(NSpace, {}, {
        default: () => [
          h(NButton, {
            size: 'small',
            type: row.enabled ? 'warning' : 'success',
            onClick: () => toggleEnabled(row)
          }, { default: () => row.enabled ? '禁用' : '启用' }),
          h(NButton, {
            size: 'small',
            onClick: () => editProduct(row)
          }, { default: () => '编辑' }),
          h(NPopconfirm, {
            onPositiveClick: () => deleteProduct(row.id)
          }, {
            trigger: () => h(NButton, {
              size: 'small',
              type: 'error'
            }, { default: () => '删除' }),
            default: () => '确定要删除这个产品吗？'
          })
        ]
      })
    }
  }
]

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

const loadProducts = async () => {
  loading.value = true
  try {
    products.value = await productApi.list(filterType.value || undefined)
  } catch (error) {
    console.error('Failed to load products:', error)
  } finally {
    loading.value = false
  }
}

const openCreateForm = () => {
  editingProduct.value = null
  formData.value = {
    name: '',
    product_type: 'sensor',
    product_key: '',
    description: '',
    manufacturer: '',
    model: ''
  }
  generateProductKey()
  showCreateForm.value = true
}

const handleSubmit = async () => {
  try {
    await formRef.value?.validate()
    if (editingProduct.value) {
      await productApi.update(editingProduct.value.id, formData.value)
    } else {
      await productApi.create(formData.value)
    }
    await loadProducts()
    showCreateForm.value = false
  } catch (error) {
    console.error('Failed to save product:', error)
    return false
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
  try {
    await productApi.delete(id)
    await loadProducts()
  } catch (error) {
    console.error('Failed to delete product:', error)
  }
}

const toggleEnabled = async (product: Product) => {
  try {
    await productApi.enable(product.id, !product.enabled)
    await loadProducts()
  } catch (error) {
    console.error('Failed to toggle product:', error)
  }
}

const cancelForm = () => {
  showCreateForm.value = false
  editingProduct.value = null
}

onMounted(() => {
  loadProducts()
})
</script>
