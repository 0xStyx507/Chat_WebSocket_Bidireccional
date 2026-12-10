import http from 'k6/http'
import { check, sleep } from 'k6'
import ws from 'k6/ws'

export const options = {
  vus: 5,
  duration: '20s',
  thresholds: {
    checks: ['rate>0.99'],
    ws_connecting: ['p(95)<1000'],
  },
}

const baseURL = __ENV.BASE_URL || 'http://localhost:8080'
const websocketBaseURL = baseURL.replace(/^http/, 'ws')

export default function () {
  const headers = { headers: { 'Content-Type': 'application/json' } }
  const email = `ws-load-${__VU}-${__ITER}-${Date.now()}@example.com`
  const register = http.post(`${baseURL}/api/v1/auth/register`, JSON.stringify({
    email,
    display_name: 'WebSocket Load Test',
    password: 'correct-password',
  }), headers)
  check(register, { 'register returns 201': (response) => response.status === 201 })
  if (register.status !== 201) return

  const room = http.post(`${baseURL}/api/v1/rooms`, JSON.stringify({ name: `WebSocket Load ${__VU}` }), headers)
  check(room, { 'room returns 201': (response) => response.status === 201 })
  if (room.status !== 201) return

  const roomID = room.json('id')
  const cookies = http.cookieJar().cookiesForURL(baseURL)
  const cookieHeader = Object.entries(cookies).map(([name, values]) => `${name}=${values[0]}`).join('; ')
  const socketURL = `${websocketBaseURL}/api/v1/rooms/${roomID}/ws`
  const response = ws.connect(socketURL, { headers: { Cookie: cookieHeader } }, (socket) => {
    socket.on('message', (raw) => {
      const event = JSON.parse(raw)
      if (event.type === 'connection.ready') {
        socket.send(JSON.stringify({ type: 'message.send', body: `hello from VU ${__VU}` }))
        return
      }
      check(event, { 'message.created received': (value) => value.type === 'message.created' })
      socket.close()
    })
    socket.on('error', () => check(false, { 'websocket has no errors': () => false }))
    socket.setTimeout(() => {
      check(false, { 'received message before timeout': () => false })
      socket.close()
    }, 5000)
  })
  check(response, { 'websocket upgrade returns 101': (value) => value && value.status === 101 })
  sleep(1)
}
