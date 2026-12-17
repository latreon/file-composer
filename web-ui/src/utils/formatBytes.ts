const units = ['B', 'KB', 'MB', 'GB']

export function formatBytes(bytes?: number): string {
    if (!bytes || bytes < 1) return '0 B'
    const unitIndex = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1)
    const value = bytes / Math.pow(1024, unitIndex)
    return `${value.toFixed(unitIndex === 0 ? 0 : 1)} ${units[unitIndex]}`
}
