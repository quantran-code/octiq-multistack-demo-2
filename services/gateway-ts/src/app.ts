import express from 'express'
import { SERVICE_NAME, SERVICE_VERSION } from './version'

export const SERVICES = [
  { name: 'catalog-go', port: 3001 },
  { name: 'orders-java', port: 3002 },
  { name: 'pricing-python', port: 3003 },
  { name: 'notify-ruby', port: 3004 }
]

export function createApp(): express.Express {
  const app = express()
  app.use(express.json())

  app.get('/health', (_req, res) => {
    res.json({ status: 'ok' })
  })

  app.get('/services', (_req, res) => {
    res.json({ services: SERVICES })
  })

  // Identifies the responding service and version: { service, version }.
  app.get('/version', (_req, res) => {
    res.json({ service: SERVICE_NAME, version: SERVICE_VERSION })
  })

  return app
}
