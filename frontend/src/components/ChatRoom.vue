<template>
  <div class="chat">
    <div class="messages">
      <div v-for="(msg, i) in messages" :key="i">{{ msg }}</div>
    </div>
    <input v-model="text" @keyup.enter="sendMessage" placeholder="输入消息..." />
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from "vue";
import { connect, subscribe } from "../services/centrifugo";

const messages = ref<string[]>([]);
const text = ref("");
const user = "user-" + Math.floor(Math.random() * 1000);
const channel = "chat";

onMounted(async () => {
  await connect(user);
  subscribe(channel, (msg) => {
    messages.value.push(`${msg.text}`);
  });
});

async function sendMessage() {
  await fetch("http://localhost:8080/send", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ channel, message: `${user}: ${text.value}` }),
  });
  text.value = "";
}
</script>

<style scoped>
.chat {
  max-width: 400px;
  margin: auto;
}
.messages {
  border: 1px solid #ccc;
  height: 300px;
  overflow-y: scroll;
  padding: 8px;
}
input {
  width: 100%;
  padding: 6px;
}
</style>
