import { spawn } from 'node:child_process'
import { existsSync } from 'node:fs'
import { resolve } from 'node:path'

const rootDir = process.cwd()
const isWindows = process.platform === 'win32'

const sdkGoExe = isWindows && process.env.USERPROFILE
  ? resolve(process.env.USERPROFILE, 'sdk', 'go', 'bin', 'go.exe')
  : null
const goCmd = sdkGoExe && existsSync(sdkGoExe) ? `"${sdkGoExe}"` : 'go'

const processes = [
  spawn(goCmd, ['run', './cmd/server'], {
    cwd: resolve(rootDir, 'backend'),
    stdio: 'inherit',
    shell: isWindows
  }),
  spawn(isWindows ? 'npm.cmd' : 'npm', ['run', 'dev'], {
    cwd: resolve(rootDir, 'frontend'),
    stdio: 'inherit',
    shell: isWindows
  })
]

let shuttingDown = false
function shutdown(code = 0) {
  if (shuttingDown) return
  shuttingDown = true
  for (const child of processes) {
    if (!child.killed) {
      child.kill('SIGTERM')
    }
  }
  process.exit(code)
}

process.on('SIGINT', () => shutdown(0))
process.on('SIGTERM', () => shutdown(0))

for (const child of processes) {
  child.on('exit', (code) => {
    if (!shuttingDown) {
      shutdown(code ?? 0)
    }
  })
}
