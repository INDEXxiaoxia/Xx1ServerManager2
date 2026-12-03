<script setup>
import {computed} from 'vue'
import {BrowserOpenURL} from '../../wailsjs/runtime/runtime'
const props=defineProps({config:{type:Object,required:true}})
const address=computed(()=>{
  const {Port,Target}=props.config
  if (!Number.isInteger(Port) || Port<1 || Port>65535) return ''
  const local=new URL('http://127.0.0.1')
  if (/^https?:\/\//i.test(Target)) {
    try {
      const target=new URL(Target)
      local.protocol=target.protocol
      local.pathname=target.pathname
      local.search=target.search
      local.hash=target.hash
    } catch { return '' }
  }
  local.port=String(Port)
  return local.href
})
</script>
<template>
  <el-link type="primary" :href="address" :disabled="!address" :title="address" @click.prevent="address && BrowserOpenURL(address)">127.0.0.1:{{config.Port}}</el-link>
</template>
