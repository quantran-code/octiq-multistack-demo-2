import request from 'supertest'
import { describe, expect, it } from 'vitest'
import { createApp, SERVICES } from './app'

describe('gateway', () => {
  it('reports health', async () => {
    const res = await request(createApp()).get('/health')
    expect(res.status).toBe(200)
    expect(res.body).toEqual({ status: 'ok' })
  })

  it('lists the other services', async () => {
    const res = await request(createApp()).get('/services')
    expect(res.status).toBe(200)
    expect(res.body.services).toEqual(SERVICES)
  })

  it('reports its service name and version', async () => {
    const res = await request(createApp()).get('/version')
    expect(res.status).toBe(200)
    expect(res.body.service).toBe('gateway-ts')
    expect(typeof res.body.version).toBe('string')
    expect(res.body.version.length).toBeGreaterThan(0)
  })
})
