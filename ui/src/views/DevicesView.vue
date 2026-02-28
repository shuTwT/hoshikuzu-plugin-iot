<template>
  <div>
    <n-space justify="space-between" align="center" style="margin-bottom: 16px;">
      <n-h2>设备管理</n-h2>
      <n-button type="primary" @click="openCreateForm">
        <template #icon>
          <n-icon><plus-outlined /></n-icon>
        </template>
        创建设备
      </n-button>
    </n-space>

    <n-space style="margin-bottom: 16px;">
      <n-select
        v-model:value="filterDeviceType"
        :options="deviceTypeOptions"
        placeholder="设备类型"
        clearable
        style="width: 150px;"
        @update:value="loadDevices"
      />
      <n-select
        v-model:value="filterStatus"
        :options="statusOptions"
        placeholder="设备状态"
        clearable
        style="width: 150px;"
        @update:value="loadDevices"
      />
      <n-select
        v-model:value="filterProduct"
        :options="productOptions"
        placeholder="关联产品"
        clearable
        style="width: 200px;"
        @update:value="loadDevices"
      />
    </n-space>

    <n-data-table
      :columns="columns"
      :data="devices"
      :loading="loading"
      :row-key="row => row.id"
    />

    <n-modal
      v-model:show="showCreateForm"
      preset="dialog"
      :title="editingDevice ? '编辑设备' : '创建设备'"
      positive-text="提交"
      negative-text="取消"
      :positive-button-props="{ type: 'primary' }"
      @positive-click="handleSubmit"
      @negative-click="cancelForm"
      style="width: 600px;"
    >
      <n-form ref="formRef" :model="formData" :rules="rules" label-placement="left" label-width="100">
        <n-form-item path="name" label="设备名称">
          <n-input v-model:value="formData.name" placeholder="请输入设备名称" />
        </n-form-item>
        <n-form-item path="device_type" label="设备类型">
          <n-select v-model:value="formData.device_type" :options="deviceTypeOptions" placeholder="请选择设备类型" />
        </n-form-item>
        <n-form-item path="product_id" label="关联产品">
          <n-select
            v-model:value="formData.product_id"
            :options="productOptions"
            placeholder="请选择关联产品"
            clearable
            @update:value="onProductChange"
          />
        </n-form-item>
        <n-form-item path="product_key" label="Product Key">
          <n-input v-model:value="formData.product_key" placeholder="选择产品自动填入" readonly />
        </n-form-item>
        <n-form-item path="device_key" label="Device Key">
          <n-input-group>
            <n-input v-model:value="formData.device_key" placeholder="点击按钮生成" readonly />
            <n-button type="primary" @click="generateDeviceKey">生成</n-button>
          </n-input-group>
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

    <n-modal
      v-model:show="showDataModal"
      preset="card"
      :title="`设备数据 - ${selectedDevice?.name || ''}`"
      style="width: 800px;"
    >
      <n-empty v-if="deviceData.length === 0" description="暂无数据" />
      <n-space v-else vertical>
        <n-card v-for="data in deviceData" :key="data.id" size="small">
          <template #header>
            <n-space justify="space-between">
              <n-text>{{ formatTime(data.timestamp) }}</n-text>
              <n-tag type="info">{{ data.data_type }}</n-tag>
            </n-space>
          </template>
          <n-code :code="JSON.stringify(data.payload, null, 2)" language="json" />
        </n-card>
      </n-space>
    </n-modal>
  </div>
</template>

<script setup lang="ts">
import { h, ref, computed, onMounted } from 'vue'
import { NButton, NSpace, NTag, NPopconfirm } from 'naive-ui'
import { deviceApi, productApi, type Device, type Product, type DeviceData } from '../api/iot'

const loading = ref(false)
const devices = ref<Device[]>([])
const products = ref<Product[]>([])
const deviceData = ref<DeviceData[]>([])
const selectedDevice = ref<Device | null>(null)
const showCreateForm = ref(false)
const showDataModal = ref(false)
const editingDevice = ref<Device | null>(null)
const filterDeviceType = ref<string | null>(null)
const filterStatus = ref<string | null>(null)
const filterProduct = ref<string | null>(null)

const formRef = ref()
const formData = ref({
  name: '',
  device_type: 'sensor',
  description: '',
  product_id: null as string | null,
  product_key: '',
  device_key: ''
})

const rules = {
  name: { required: true, message: '请输入设备名称', trigger: 'blur' },
  device_type: { required: true, message: '请选择设备类型', trigger: 'change' }
}

const deviceTypeOptions = [
  { label: '传感器', value: 'sensor' },
  { label: '执行器', value: 'actuator' },
  { label: '网关', value: 'gateway' }
]

const statusOptions = [
  { label: '在线', value: 'online' },
  { label: '离线', value: 'offline' }
]

const productOptions = computed(() => 
  products.value.map(p => ({
    label: p.name,
    value: p.id
  }))
)

const getDeviceTypeLabel = (type: string) => {
  const item = deviceTypeOptions.find(opt => opt.value === type)
  return item?.label || type
}

const formatTime = (timestamp: number) => {
  return new Date(timestamp * 1000).toLocaleString('zh-CN')
}

const columns = [
  {
    title: '设备名称',
    key: 'name'
  },
  {
    title: '设备类型',
    key: 'device_type',
    render(row: Device) {
      return getDeviceTypeLabel(row.device_type)
    }
  },
  {
    title: 'Product Key',
    key: 'product_key',
    render(row: Device) {
      return row.product_key || '-'
    }
  },
  {
    title: 'Device Key',
    key: 'device_key',
    render(row: Device) {
      return row.device_key || '-'
    }
  },
  {
    title: '状态',
    key: 'status',
    render(row: Device) {
      return h(NTag, {
        type: row.status === 'online' ? 'success' : 'error'
      }, { default: () => row.status === 'online' ? '在线' : '离线' })
    }
  },
  {
    title: '启用状态',
    key: 'enabled',
    render(row: Device) {
      return h(NTag, {
        type: row.enabled ? 'success' : 'warning'
      }, { default: () => row.enabled ? '已启用' : '已禁用' })
    }
  },
  {
    title: '操作',
    key: 'actions',
    width: 280,
    render(row: Device) {
      return h(NSpace, {}, {
        default: () => [
          h(NButton, {
            size: 'small',
            type: 'info',
            onClick: () => viewData(row)
          }, { default: () => '查看数据' }),
          h(NButton, {
            size: 'small',
            type: row.enabled ? 'warning' : 'success',
            onClick: () => toggleEnabled(row)
          }, { default: () => row.enabled ? '禁用' : '启用' }),
          h(NButton, {
            size: 'small',
            onClick: () => editDevice(row)
          }, { default: () => '编辑' }),
          h(NPopconfirm, {
            onPositiveClick: () => deleteDevice(row.id)
          }, {
            trigger: () => h(NButton, {
              size: 'small',
              type: 'error'
            }, { default: () => '删除' }),
            default: () => '确定要删除这个设备吗？'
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

const generateDeviceKey = () => {
  formData.value.device_key = generateRandomKey()
}

const onProductChange = (value: string | null) => {
  if (value) {
    const product = products.value.find(p => p.id === value)
    if (product && product.product_key) {
      formData.value.product_key = product.product_key
    }
  } else {
    formData.value.product_key = ''
  }
}

const openCreateForm = () => {
  editingDevice.value = null
  formData.value = {
    name: '',
    device_type: 'sensor',
    description: '',
    product_id: null,
    product_key: '',
    device_key: ''
  }
  generateDeviceKey()
  showCreateForm.value = true
}

const loadProducts = async () => {
  try {
    products.value = await productApi.list()
  } catch (error) {
    console.error('Failed to load products:', error)
  }
}

const loadDevices = async () => {
  loading.value = true
  try {
    devices.value = await deviceApi.list({
      device_type: filterDeviceType.value || undefined,
      status: filterStatus.value || undefined,
      product_id: filterProduct.value || undefined
    })
  } catch (error) {
    console.error('Failed to load devices:', error)
  } finally {
    loading.value = false
  }
}

const handleSubmit = async () => {
  try {
    await formRef.value?.validate()
    if (editingDevice.value) {
      await deviceApi.update(editingDevice.value.id, formData.value)
    } else {
      await deviceApi.create(formData.value)
    }
    await loadDevices()
    showCreateForm.value = false
  } catch (error) {
    console.error('Failed to save device:', error)
    return false
  }
}

const editDevice = (device: Device) => {
  editingDevice.value = device
  formData.value = {
    name: device.name,
    device_type: device.device_type,
    description: device.description,
    product_id: device.product_id || null,
    product_key: device.product_key,
    device_key: device.device_key
  }
  showCreateForm.value = true
}

const deleteDevice = async (id: string) => {
  try {
    await deviceApi.delete(id)
    await loadDevices()
  } catch (error) {
    console.error('Failed to delete device:', error)
  }
}

const toggleEnabled = async (device: Device) => {
  try {
    await deviceApi.enable(device.id, !device.enabled)
    await loadDevices()
  } catch (error) {
    console.error('Failed to toggle device:', error)
  }
}

const viewData = async (device: Device) => {
  try {
    selectedDevice.value = device
    deviceData.value = await deviceApi.getData(device.id, 50)
    showDataModal.value = true
  } catch (error) {
    console.error('Failed to load device data:', error)
  }
}

const cancelForm = () => {
  showCreateForm.value = false
  editingDevice.value = null
}

onMounted(() => {
  loadProducts()
  loadDevices()
})
</script>
