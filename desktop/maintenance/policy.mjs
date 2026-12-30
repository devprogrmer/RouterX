// Pure presentation decisions. Only the trusted native coordinator may act on a request.
const operations = new Set(['install','update','repair','reset','remove'])
export function plan(action, state) {
  if (!operations.has(action)) throw new Error('Unsupported operation')
  if (state.pending) return 'recover'
  if (state.busy || state.playing !== false) return 'defer'
  if (!['standard','native'].includes(state.profile)) return 'unsupported'
  if (state.installed !== (action !== 'install')) return 'inventory'
  if (action !== 'remove' && action !== 'reset' && !state.spaceOK) return 'space'
  if (state.profile === 'native' && !state.coordinator) return 'coordinator'
  if (!state.trusted) return 'untrusted'
  if (!state.consent) return 'confirm'
  return 'request'
}

export function removal(action, state, erase = false) {
  if (!['reset','remove'].includes(action) || plan(action, state) !== 'request')
    throw new Error('Consent and matching installed profile required')
  if ((action === 'reset' || erase) && !state.eraseConsent) throw new Error('Confirm data removal')
  return {
    stopOwnedService: action === 'remove',
    removeOwnedDriver: action === 'remove' && state.profile === 'native',
    resetPreferences: action === 'reset' || erase,
    preserveDeviceIdentity: true
  }
}

// A process exit code alone is insufficient to declare success.
export function outcome(action, result) {
  if (!operations.has(action) || !result) return 'unknown'
  if (result.reboot) return 'restart'
  if (result.failed) return result.restored === true ? 'restored' : 'recover'
  if (result.complete !== true || result.verified !== true) return 'checking'
  if (action === 'remove' && (result.ownedResidue !== false || result.networkRestored !== true))
    return 'recover'
  return 'done'
}
