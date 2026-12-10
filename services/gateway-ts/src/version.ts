import { readFileSync } from 'node:fs'
import { join } from 'node:path'

export const SERVICE_NAME = 'gateway-ts'

interface PackageManifest {
  version?: string
}

// Resolve the manifest relative to this file so it works both when running
// from src (vitest) and from dist (npm run build / npm start).
const manifest = JSON.parse(
  readFileSync(join(__dirname, '..', 'package.json'), 'utf8')
) as PackageManifest

export const SERVICE_VERSION = manifest.version ?? '0.0.0'
