import http from 'k6/http'
import { check, sleep } from 'k6'

export const options = {
  vus: 5,
  duration: '30s',
  thresholds: {
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(95)<2000'],
  },
}

const baseURL = __ENV.BASE_URL || 'http://localhost:8080'

export default function () {
  const email = `load-${__VU}-${__ITER}-${Date.now()}@example.com`
  const headers = { headers: { 'Content-Type': 'application/json' } }
  const register = http.post(`${baseURL}/api/v1/auth/register`, JSON.stringify({
    email,
    display_name: 'Load Test',
    password: 'correct-password',
  }), headers)
  check(register, { 'register returns 201': (response) => response.status === 201 })

  const room = http.post(`${baseURL}/api/v1/rooms`, JSON.stringify({ name: `Load Room ${__VU}` }), headers)
  check(room, { 'room returns 201': (response) => response.status === 201 })

  if (room.status === 201) {
    const roomID = room.json('id')
    const messages = http.get(`${baseURL}/api/v1/rooms/${roomID}/messages`)
    check(messages, { 'messages returns 200': (response) => response.status === 200 })
  }
  sleep(1)
}
