<script setup>
import { ref, watch } from "vue";
import axios from "axios";

const apiNodeUrl =
  window?.__APP_CONFIG__?.VITE_API_NODE_URL || import.meta.env.VITE_API_NODE_URL;
const apiGoUrl =
  window?.__APP_CONFIG__?.VITE_API_GO_URL || import.meta.env.VITE_API_GO_URL;
defineProps({
  msg: String,
})


const rows = ref(0);
const cols = ref(0);
const matrix = ref([]);
const goResponse = ref(0)
const nodeResponseQ = ref(0)
const nodeResponseR = ref(0)
const formData = ref({
  matrix: matrix
})

const generateMatrix = () => {
  goResponse.value = []
  nodeResponseQ.value = []
  nodeResponseR.value = []
  matrix.value = Array.from({ length: rows.value }, () =>
    Array.from({ length: cols.value }, () => "")
  );
};

watch([rows, cols], ([newRows, newCols]) => {
  if (Number(newRows) > 0 && Number(newCols) > 0) {
    generateMatrix();
  } else {
    matrix.value = []; 
  }
});


const allowOneDigit = (row, col, event) => {
  let val = event.target.value.replace(/\D/g, "");
  if(val){
    matrix.value[row][col] = parseInt(val);
  }else{
    matrix.value[row][col] = "";
  }
};

const sendGoPost = async () => {
  try {
    const res = await axios.post(apiGoUrl, formData.value)
    goResponse.value = res.data
    console.log("POST response:", res.data)
  } catch (error) {
    console.error("Error sending POST:", error)
  }
}

const sendNodePost = async () => {
  try {
    console.log(goResponse)
    const resQ = await axios.post(apiNodeUrl, goResponse.value.q)
    const resR = await axios.post(apiNodeUrl, goResponse.value.r)

    nodeResponseQ.value = resQ.data
    nodeResponseR.value = resR.data
    console.log("POST response Q:", resQ.data)
    console.log("POST response R:", resR.data)
  } catch (error) {
    console.error("Error sending POST:", error)
  }
}

</script>

<template>
  <h1>{{ msg }}</h1>


  <div>
    <h2>Ingresa la Matriz:</h2>
    <label>
      Filas:
      <input type="number" v-model.number="rows" min="1" />
    </label>
    <label>
      Columnas:
      <input type="number" v-model.number="cols" min="1" />
    </label>

    <div v-if="matrix.length" style="margin-top: 1em; align-items: center; display: flex; flex-direction: column;margin-bottom: 10px;">
      <div v-for="(row, i) in matrix" :key="i" style="display: flex; gap: 5px; margin-bottom: 5px;">
        <input
          v-for="(val, j) in row"
          :key="j"
          type="text"
          v-model="matrix[i][j]"
          @input="allowOneDigit(i, j, $event)"
          style="width: 30px; text-align: center;"
        />
      </div>
    </div>
  </div>

<button @click="sendGoPost" style="margin-top: 20px ;">Obtener Matrices QR</button>

<h2 v-if="goResponse?.error" >Ocurrio un problema : {{goResponse?.error}}</h2>

<div v-if="goResponse?.q?.length || goResponse?.r?.length" style="margin-top: 1em; display: flex; gap: 20px; justify-content: center; margin-bottom: 10px;">
  <!-- Matriz Q -->
  <div v-if="goResponse?.q?.length" style="display: flex; flex-direction: column; align-items: center;">
    <h4>Matriz Q</h4>
    <div v-for="(row, i) in goResponse?.q" :key="i" style="display: flex; gap: 5px; margin-bottom: 5px;">
      <input
        v-for="(val, j) in row"
        :key="j"
        type="text"
        maxlength="1"
        v-model="goResponse.q[i][j]"
        style="width: 30px; text-align: center;"
      />
    </div>
  </div>

  <!-- Matriz R -->
  <div v-if="goResponse?.r?.length" style="display: flex; flex-direction: column; align-items: center;">
    <h4>Matriz R</h4>
    <div v-for="(row, i) in goResponse?.r" :key="i" style="display: flex; gap: 5px; margin-bottom: 5px;">
      <input
        v-for="(val, j) in row"
        :key="j"
        type="text"
        maxlength="1"
        v-model="goResponse.r[i][j]"
        style="width: 30px; text-align: center;"
      />
    </div>
  </div>
</div>

<button  v-if="goResponse?.r?.length && goResponse?.q.length" @click="sendNodePost" style="margin-top: 20px ;">Procesar Matrices</button>

<div v-if="nodeResponseQ?.max || nodeResponseR?.max" style="margin-top: 2em; display: flex; gap: 40px; justify-content: center; margin-bottom: 20px;">
  <!-- Estadísticas Matriz Q -->
  <div style="border: 1px solid #555; padding: 20px; border-radius: 8px; min-width: 300px;">
    <h3 style="text-align: center; margin-bottom: 15px; border-bottom: 2px solid #fff; padding-bottom: 8px;">Estadísticas Matriz Q</h3>
    <div style="display: flex; flex-direction: column; gap: 8px;">
      <div v-if="nodeResponseQ?.max" style="display: flex; justify-content: space-between; padding: 5px 0; border-bottom: 1px solid #444;">
        <span style="font-weight: 600;">Máximo:</span>
        <span>{{ nodeResponseQ.max }}</span>
      </div>
      <div v-if="nodeResponseQ?.max" style="display: flex; justify-content: space-between; padding: 5px 0; border-bottom: 1px solid #444;">
        <span style="font-weight: 600;">Mínimo:</span>
        <span>{{ nodeResponseQ.min }}</span>
      </div>
      <div v-if="nodeResponseQ?.sum" style="display: flex; justify-content: space-between; padding: 5px 0; border-bottom: 1px solid #444;">
        <span style="font-weight: 600;">Suma total:</span>
        <span>{{ nodeResponseQ.sum }}</span>
      </div>
      <div v-if="nodeResponseQ?.avr" style="display: flex; justify-content: space-between; padding: 5px 0; border-bottom: 1px solid #444;">
        <span style="font-weight: 600;">Promedio:</span>
        <span>{{ parseFloat(nodeResponseQ.avr).toFixed(3) }}</span>
      </div>
      <div v-if="nodeResponseQ?.isDiagonal !== undefined" style="display: flex; justify-content: space-between; padding: 5px 0;">
        <span style="font-weight: 600;">¿Es diagonal?:</span>
        <span :style="{ color: nodeResponseQ.isDiagonal ? '#28a745' : '#dc3545', fontWeight: 'bold' }">
          {{ nodeResponseQ.isDiagonal ? 'Sí' : 'No' }}
        </span>
      </div>
    </div>
  </div>

  <!-- Estadísticas Matriz R -->
  <div style="border: 1px solid #555; padding: 20px; border-radius: 8px; min-width: 300px;">
    <h3 style="text-align: center; margin-bottom: 15px; border-bottom: 2px solid #fff; padding-bottom: 8px;">Estadísticas Matriz R</h3>
    <div style="display: flex; flex-direction: column; gap: 8px;">
      <div v-if="nodeResponseR?.max" style="display: flex; justify-content: space-between; padding: 5px 0; border-bottom: 1px solid #444;">
        <span style="font-weight: 600;">Máximo:</span>
        <span>{{ nodeResponseR.max }}</span>
      </div>
      <div v-if="nodeResponseR?.max" style="display: flex; justify-content: space-between; padding: 5px 0; border-bottom: 1px solid #444;">
        <span style="font-weight: 600;">Mínimo:</span>
        <span>{{ nodeResponseR.min }}</span>
      </div>
      <div v-if="nodeResponseR?.sum" style="display: flex; justify-content: space-between; padding: 5px 0; border-bottom: 1px solid #444;">
        <span style="font-weight: 600;">Suma total:</span>
        <span>{{ nodeResponseR.sum }}</span>
      </div>
      <div v-if="nodeResponseR?.avr" style="display: flex; justify-content: space-between; padding: 5px 0; border-bottom: 1px solid #444;">
        <span style="font-weight: 600;">Promedio:</span>
        <span>{{ parseFloat(nodeResponseR.avr).toFixed(3) }}</span>
      </div>
      <div v-if="nodeResponseR?.isDiagonal !== undefined" style="display: flex; justify-content: space-between; padding: 5px 0;">
        <span style="font-weight: 600;">¿Es diagonal?:</span>
        <span :style="{ color: nodeResponseR.isDiagonal ? '#28a745' : '#dc3545', fontWeight: 'bold' }">
          {{ nodeResponseR.isDiagonal ? 'Sí' : 'No' }}
        </span>
      </div>
    </div>
  </div>
</div>

</template>
