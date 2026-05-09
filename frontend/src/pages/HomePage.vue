<script setup lang="ts">
import { useCounterStore } from '../stores/counter';
import HelloWorld from '../components/HelloWorld.vue';

const counter = useCounterStore();
</script>

<template>
  <HelloWorld msg="Wails + Vue" />
  <div class="counter">
    <p>Pinia Counter: {{ counter.count }}</p>
    <button class="btn" @click="counter.increment">+</button>
    <button class="btn" @click="counter.decrement">-</button>
  </div>
</template>

<style scoped>
.counter {
  margin-top: 1rem;
  text-align: center;
}
.counter p {
  margin-bottom: 0.5rem;
}
.counter .btn {
  width: 36px;
  height: 28px;
  line-height: 28px;
  margin: 0 4px;
  padding: 0;
  border: none;
  border-radius: 3px;
  cursor: pointer;
}
</style>
