import test from 'node:test'
import assert from 'node:assert/strict'
import {
  formatCapacityBytes,
  formatUnknown,
  groupVolumes,
  isValidRecoveryPasswordFormat,
} from './volumeFormat.ts'

test('formatCapacityBytes handles missing, small, and large uint64 decimal strings', () => {
  assert.equal(formatCapacityBytes(undefined), 'Unavailable')
  assert.equal(formatCapacityBytes('512'), '512 B')
  assert.equal(formatCapacityBytes('1073741824'), '1.0 GB')
  assert.equal(formatCapacityBytes('1099511627776'), '1.0 TB')
})

test('formatUnknown handles unknown and absent values', () => {
  assert.equal(formatUnknown(undefined), 'Unknown')
  assert.equal(formatUnknown('unknown'), 'Unknown')
  assert.equal(formatUnknown('xts_aes_256'), 'xts aes 256')
})

test('isValidRecoveryPasswordFormat validates 8x6 digits with optional hyphens/spaces', () => {
  assert.equal(
    isValidRecoveryPasswordFormat('111111-222222-333333-444444-555555-666666-777777-888888'),
    true,
  )
  assert.equal(
    isValidRecoveryPasswordFormat('111111 222222 333333 444444 555555 666666 777777 888888'),
    true,
  )
  assert.equal(isValidRecoveryPasswordFormat('12345'), false)
  assert.equal(isValidRecoveryPasswordFormat('111111-222222-abcdef-444444-555555-666666-777777-888888'), false)
})

test('groupVolumes groups by isOsVolume and driveType without hardcoding C:', () => {
  const vols = [
    { volumeId: '1', driveLetter: 'E:', driveType: 'fixed', isOsVolume: true },
    { volumeId: '2', driveLetter: 'C:', driveType: 'fixed', isOsVolume: false },
    { volumeId: '3', driveLetter: 'D:', driveType: 'removable', isOsVolume: false },
    { volumeId: '4', driveLetter: 'F:', driveType: 'optical', isOsVolume: false },
  ]
  const g = groupVolumes(vols)
  assert.equal(g.system.length, 1)
  assert.equal(g.system[0].driveLetter, 'E:')
  assert.equal(g.data.length, 2)
  assert.equal(g.other.length, 1)
})
