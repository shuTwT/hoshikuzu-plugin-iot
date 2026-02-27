export interface Product {
  id: string
  name: string
  product_type: string
  description: string
  manufacturer: string
  model: string
  specifications: Record<string, any>
  metadata: Record<string, any>
  enabled: boolean
  created_at: number
  updated_at: number
}

export interface Device {
  id: string
  name: string
  device_type: string
  protocol: string
  endpoint: string
  description: string
  status: string
  product_id: string
  product_key: string
  device_key: string
  config: Record<string, any>
  metadata: Record<string, any>
  enabled: boolean
  created_at: number
  updated_at: number
}

export interface DeviceData {
  id: string
  device_id: string
  product_key: string
  device_key: string
  data_type: string
  payload: Record<string, any>
  timestamp: number
  raw_payload: string
}

const API_BASE = '/api/v1/iot'

export const productApi = {
  async list(productType?: string): Promise<Product[]> {
    const params = new URLSearchParams()
    if (productType) params.append('product_type', productType)
    const response = await fetch(`${API_BASE}/products?${params}`)
    if (!response.ok) throw new Error('Failed to fetch products')
    return response.json()
  },

  async get(id: string): Promise<Product> {
    const response = await fetch(`${API_BASE}/products/${id}`)
    if (!response.ok) throw new Error('Failed to fetch product')
    return response.json()
  },

  async create(data: Partial<Product>): Promise<Product> {
    const response = await fetch(`${API_BASE}/products`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data)
    })
    if (!response.ok) throw new Error('Failed to create product')
    return response.json()
  },

  async update(id: string, data: Partial<Product>): Promise<void> {
    const response = await fetch(`${API_BASE}/products/${id}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data)
    })
    if (!response.ok) throw new Error('Failed to update product')
  },

  async delete(id: string): Promise<void> {
    const response = await fetch(`${API_BASE}/products/${id}`, {
      method: 'DELETE'
    })
    if (!response.ok) throw new Error('Failed to delete product')
  },

  async enable(id: string, enabled: boolean): Promise<void> {
    const response = await fetch(`${API_BASE}/products/${id}/enable?enabled=${enabled}`, {
      method: 'PUT'
    })
    if (!response.ok) throw new Error('Failed to enable/disable product')
  }
}

export const deviceApi = {
  async list(filters?: { device_type?: string; status?: string; product_id?: string }): Promise<Device[]> {
    const params = new URLSearchParams()
    if (filters?.device_type) params.append('device_type', filters.device_type)
    if (filters?.status) params.append('status', filters.status)
    if (filters?.product_id) params.append('product_id', filters.product_id)
    const response = await fetch(`${API_BASE}/devices?${params}`)
    if (!response.ok) throw new Error('Failed to fetch devices')
    return response.json()
  },

  async get(id: string): Promise<Device> {
    const response = await fetch(`${API_BASE}/devices/${id}`)
    if (!response.ok) throw new Error('Failed to fetch device')
    return response.json()
  },

  async create(data: Partial<Device>): Promise<Device> {
    const response = await fetch(`${API_BASE}/devices`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data)
    })
    if (!response.ok) throw new Error('Failed to create device')
    return response.json()
  },

  async update(id: string, data: Partial<Device>): Promise<void> {
    const response = await fetch(`${API_BASE}/devices/${id}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data)
    })
    if (!response.ok) throw new Error('Failed to update device')
  },

  async delete(id: string): Promise<void> {
    const response = await fetch(`${API_BASE}/devices/${id}`, {
      method: 'DELETE'
    })
    if (!response.ok) throw new Error('Failed to delete device')
  },

  async enable(id: string, enabled: boolean): Promise<void> {
    const response = await fetch(`${API_BASE}/devices/${id}/enable?enabled=${enabled}`, {
      method: 'PUT'
    })
    if (!response.ok) throw new Error('Failed to enable/disable device')
  },

  async getData(deviceId: string, limit: number = 100): Promise<DeviceData[]> {
    const response = await fetch(`${API_BASE}/devices/${deviceId}/data?limit=${limit}`)
    if (!response.ok) throw new Error('Failed to fetch device data')
    return response.json()
  }
}
