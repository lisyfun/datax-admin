import { defineStore } from 'pinia'
import { listConnections, type RedisConnectionInfo } from '@/api/redis'

let inflightFetch: Promise<void> | null = null

export const useRedisStore = defineStore('redis', {
  state: () => ({
    connections: [] as (RedisConnectionInfo & { favorite?: boolean })[],
    currentConnId: undefined as number | undefined,
    loading: false,
    loaded: false,
    keyword: '' as string,
  }),
  actions: {
    async fetchConnections(force = false) {
      if (!force && this.loaded) {
        return
      }
      if (inflightFetch) {
        return inflightFetch
      }
      this.loading = true
      const req = (async () => {
        try {
          const { data } = await listConnections({ page: 1, page_size: 100 })
          const favMap = new Map(this.connections.map((c) => [c.id, !!c.favorite]))
          this.connections = (data.items || []).map((c: any) => ({
            ...c,
            favorite: favMap.get(c.id) ?? Boolean(c.favorite),
          }))
          const currentStillExists = this.connections.some((c) => c.id === this.currentConnId)
          if (!currentStillExists) {
            this.currentConnId = this.connections[0]?.id
          }
          this.loaded = true
        } finally {
          this.loading = false
          inflightFetch = null
        }
      })()
      inflightFetch = req
      return req
    },
    setCurrent(id?: number) { this.currentConnId = id },
    setKeyword(kw: string) { this.keyword = kw },
    toggleFavorite(id: number) {
      const idx = this.connections.findIndex(c => c.id === id)
      if (idx >= 0) this.connections[idx].favorite = !this.connections[idx].favorite
    },
    filtered(): (RedisConnectionInfo & { favorite?: boolean })[] {
      const kw = this.keyword.trim().toLowerCase()
      const list = kw ? this.connections.filter(c => c.name.toLowerCase().includes(kw) || c.host.toLowerCase().includes(kw)) : this.connections
      return [...list].sort((a, b) => Number(!!b.favorite) - Number(!!a.favorite))
    },
  }
})
