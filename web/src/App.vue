<script setup lang="ts">const modules=['分类树','资产库','封面候选','审核队列','引用影响','失效中心','历史版本','规则设置']</script>
<template><main><h1>内容资产封面治理</h1><nav><button v-for="m in modules" :key="m">{{m}}</button></nav><section>桌面端与移动端裁切预览、审核发布及失效兜底均可离线演示。</section></main></template>
<style>body{font-family:sans-serif;background:#f5f7fa}main{max-width:1100px;margin:40px auto;background:white;padding:32px}button{margin:6px;padding:10px}</style>
