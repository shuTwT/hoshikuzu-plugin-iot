<template>
  <div class="iot-container">
    <h1>IoT Device Management</h1>
    
    <div class="device-list">
      <h2>Devices</h2>
      <div v-if="devices.length === 0" class="empty-state">
        No devices registered
      </div>
      <div v-else class="device-grid">
        <div v-for="device in devices" :key="device.id" class="device-card">
          <h3>{{ device.name }}</h3>
          <p><strong>Type:</strong> {{ device.device_type }}</p>
          <p><strong>Protocol:</strong> {{ device.protocol }}</p>
          <p><strong>Status:</strong> {{ device.status }}</p>
          <p><strong>Enabled:</strong> {{ device.enabled ? 'Yes' : 'No' }}</p>
          <div class="device-actions">
            <button @click="toggleDevice(device)" :class="{ active: device.enabled }">
              {{ device.enabled ? 'Disable' : 'Enable' }}
            </button>
            <button @click="viewDeviceData(device)">View Data</button>
          </div>
        </div>
      </div>
    </div>
    
    <div class="register-form">
      <h2>Register New Device</h2>
      <form @submit.prevent="registerDevice">
        <div class="form-group">
          <label>Name:</label>
          <input v-model="newDevice.name" required />
        </div>
        <div class="form-group">
          <label>Type:</label>
          <select v-model="newDevice.device_type" required>
            <option value="sensor">Sensor</option>
            <option value="actuator">Actuator</option>
            <option value="gateway">Gateway</option>
          </select>
        </div>
        <div class="form-group">
          <label>Protocol:</label>
          <select v-model="newDevice.protocol" required>
            <option value="mqtt">MQTT</option>
            <option value="http">HTTP</option>
            <option value="coap">CoAP</option>
            <option value="modbus">Modbus</option>
            <option value="custom">Custom</option>
          </select>
        </div>
        <div class="form-group">
          <label>Endpoint:</label>
          <input v-model="newDevice.endpoint" required />
        </div>
        <div class="form-group">
          <label>Description:</label>
          <textarea v-model="newDevice.description"></textarea>
        </div>
        <button type="submit">Register Device</button>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'

interface Device {
  id: string
  name: string
  device_type: string
  protocol: string
  endpoint: string
  description: string
  status: string
  enabled: boolean
}

const devices = ref<Device[]>([])
const newDevice = ref({
  name: '',
  device_type: 'sensor',
  protocol: 'mqtt',
  endpoint: '',
  description: ''
})

const loadDevices = async () => {
  try {
    const response = await fetch('/api/v1/iot/devices')
    if (response.ok) {
      devices.value = await response.json()
    }
  } catch (error) {
    console.error('Failed to load devices:', error)
  }
}

const registerDevice = async () => {
  try {
    const response = await fetch('/api/v1/iot/devices', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify(newDevice.value)
    })
    if (response.ok) {
      await loadDevices()
      newDevice.value = {
        name: '',
        device_type: 'sensor',
        protocol: 'mqtt',
        endpoint: '',
        description: ''
      }
    }
  } catch (error) {
    console.error('Failed to register device:', error)
  }
}

const toggleDevice = async (device: Device) => {
  try {
    const response = await fetch(`/api/v1/iot/devices/${device.id}/enable?enabled=${!device.enabled}`, {
      method: 'PUT'
    })
    if (response.ok) {
      await loadDevices()
    }
  } catch (error) {
    console.error('Failed to toggle device:', error)
  }
}

const viewDeviceData = (device: Device) => {
  console.log('View data for device:', device.id)
}

onMounted(() => {
  loadDevices()
})
</script>

<style scoped>
.iot-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
  font-family: Arial, sans-serif;
}

h1 {
  color: #333;
  margin-bottom: 30px;
}

h2 {
  color: #555;
  margin-bottom: 20px;
}

.device-list {
  margin-bottom: 40px;
}

.empty-state {
  text-align: center;
  color: #999;
  padding: 40px;
  background: #f5f5f5;
  border-radius: 8px;
}

.device-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 20px;
}

.device-card {
  background: white;
  border: 1px solid #ddd;
  border-radius: 8px;
  padding: 20px;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
}

.device-card h3 {
  margin-top: 0;
  color: #333;
}

.device-card p {
  margin: 8px 0;
  color: #666;
}

.device-actions {
  margin-top: 15px;
  display: flex;
  gap: 10px;
}

.device-actions button {
  padding: 8px 16px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  background: #007bff;
  color: white;
}

.device-actions button:hover {
  background: #0056b3;
}

.device-actions button.active {
  background: #28a745;
}

.register-form {
  background: white;
  border: 1px solid #ddd;
  border-radius: 8px;
  padding: 20px;
}

.form-group {
  margin-bottom: 15px;
}

.form-group label {
  display: block;
  margin-bottom: 5px;
  color: #555;
  font-weight: bold;
}

.form-group input,
.form-group select,
.form-group textarea {
  width: 100%;
  padding: 8px;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 14px;
}

.form-group textarea {
  min-height: 80px;
  resize: vertical;
}

button[type="submit"] {
  background: #28a745;
  color: white;
  padding: 10px 20px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 16px;
}

button[type="submit"]:hover {
  background: #218838;
}
</style>
