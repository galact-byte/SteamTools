<script setup>
import WishlistView from './WishlistView.vue'
import SteampyCdkView from './SteampyCdkView.vue'
import HumbleBundlesView from './HumbleBundlesView.vue'
import SmisExchangeView from './SmisExchangeView.vue'

const tab = defineModel('tab', { type: String, default: 'wishlist' })

defineProps({
  wishlistResult: { type: Object, default: null },
  wishlistLoading: { type: Boolean, default: false },
  wishlistError: { type: String, default: '' },
  humbleResult: { type: Object, default: null },
  humbleLoading: { type: Boolean, default: false },
  humbleError: { type: String, default: '' },
  accounts: { type: Array, default: () => [] },
  accountId: { type: String, default: '' },
  region: { type: String, default: 'CN' },
})

const emit = defineEmits(['query-wishlist', 'refresh-humble', 'toast'])

const TABS = [
  { id: 'wishlist', label: '愿望单降价' },
  { id: 'steampy', label: 'SteamPy CDK' },
  { id: 'humble', label: 'Humble 捆绑' },
  { id: 'smis', label: '饰品挂刀' },
]
</script>

<template>
  <div class="d-space-top">
    <div class="d-space-head">
      <h1>愿望单与淘折扣</h1>
      <p>顶部直切愿望单跨区比价、SteamPy 国区激活码、Humble 捆绑包与饰品挂刀行情。</p>
    </div>
    <div class="d-sub-tabs">
      <button
        v-for="t in TABS"
        :key="t.id"
        class="d-sub-tab"
        :class="{ on: tab === t.id }"
        @click="tab = t.id"
      >
        {{ t.label }}
      </button>
    </div>
  </div>

  <div class="d-embed-wrap">
    <KeepAlive>
      <WishlistView
        v-if="tab === 'wishlist'"
        :result="wishlistResult"
        :loading="wishlistLoading"
        :error="wishlistError"
        :accounts="accounts"
        :account-id="accountId"
        :region="region"
        @toast="emit('toast', $event)"
      >
        <template #query>
          <button class="btn ghost" :disabled="wishlistLoading" @click="emit('query-wishlist')">
            {{ wishlistLoading ? '查询中' : '刷新愿望单' }}
          </button>
        </template>
      </WishlistView>
      <SteampyCdkView v-else-if="tab === 'steampy'" @toast="emit('toast', $event)" />
      <HumbleBundlesView
        v-else-if="tab === 'humble'"
        :result="humbleResult"
        :loading="humbleLoading"
        :error="humbleError"
        @refresh="emit('refresh-humble')"
        @toast="emit('toast', $event)"
      />
      <SmisExchangeView v-else @toast="emit('toast', $event)" />
    </KeepAlive>
  </div>
</template>
