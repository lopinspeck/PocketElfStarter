<script setup>
// Line@串接的獨立入口。新增本課功能時，只在這裡組合元件，避免改到其他工具。
import Prototype from '../../frontend/src/Prototype.vue'
defineOptions({ inheritAttrs: false })
</script>
<template><Prototype v-if="$attrs.spec" v-bind="$attrs" /></template>
