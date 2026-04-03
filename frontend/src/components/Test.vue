<template>
    <div>
        <input v-model="userName" placeholder="请输入用户名"/>
        <button @click="callGoBackend">调用后端</button>
        <p>后端返回结果：{{ message }}</p>
    </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { GetUserInfo } from '../../wailsjs/go/main/App';

const userName = ref('')
const message = ref('')

async function callGoBackend() {
    const res = await GetUserInfo()
    message.value = JSON.stringify(res)
}
</script>