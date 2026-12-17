<script setup lang='ts'>
import { ref, computed } from 'vue';
import { useRouter } from 'vue-router';
import { authService } from '../../services/api';
import { hashMD5 } from '../../utils/md5';

const router = useRouter();

const username = ref('');
const password = ref('');
const loading = ref(false);
const errorMessage = ref('');

const isFormIncomplete = computed(() => !username.value.trim() || !password.value.trim());

const handleLogin = async () => {
    if (isFormIncomplete.value) {
        errorMessage.value = 'Username dan Password wajib diisi!';
        return;
    }

    loading.value = true;
    errorMessage.value = '';

    try {
        // Backend expects MD5 hex digest instead of plain-text password over the wire.
        const hashedPassword = hashMD5(password.value.trim());

        const result = await authService.login({
            username: username.value.trim(),
            password: hashedPassword,
        });

        if (result.status === 'success') {
            router.push('/dashboard');
        } else {
            errorMessage.value = result.message || 'Login gagal, periksa kembali username dan password Anda.';
        }
    } catch (error) {
        errorMessage.value = 'Terjadi kesalahan pada server atau koneksi jaringan.';
        console.error('[AUTH_LOGIN_ERROR] Gagal melakukan autentikasi:', error);
    } finally {
        loading.value = false;
    }
};
</script>

<template>
  <main class="min-vh-100 w-100 d-flex align-items-center justify-content-center p-3 p-sm-4 login-wrapper">
    <div class="shadcn-card w-100" style="max-width: 400px;">
      <div class="border-bottom py-3 px-4 d-flex align-items-center gap-2">
        <i class="bi bi-heart-fill text-primary fs-5" aria-hidden="true"></i>
        <span class="fw-bold text-primary fs-6">Wedding Planner</span>
      </div>

      <div class="p-4">
        <div class="mb-3">
          <h1 class="h5 fw-bold mb-1 text-dark">Masuk ke Akun</h1>
          <p class="text-secondary small mb-0">Masukkan username dan password untuk melanjutkan.</p>
        </div>

        <div v-if="errorMessage" class="alert alert-danger py-2 px-3 small d-flex align-items-center gap-2" role="alert">
          <i class="bi bi-exclamation-circle-fill flex-shrink-0" aria-hidden="true"></i>
          <span>{{ errorMessage }}</span>
        </div>

        <form @submit.prevent="handleLogin">
          <div class="mb-3">
            <label for="login-username" class="form-label small fw-semibold text-dark mb-1">Username</label>
            <input
              id="login-username"
              v-model="username"
              type="text"
              class="form-control login-input"
              placeholder="Masukkan username"
              autocomplete="username"
              required
            >
          </div>
          <div class="mb-4">
            <label for="login-password" class="form-label small fw-semibold text-dark mb-1">Password</label>
            <input
              id="login-password"
              v-model="password"
              type="password"
              class="form-control login-input"
              placeholder="Masukkan password"
              autocomplete="current-password"
              required
            >
          </div>
          <button type="submit" class="btn btn-primary w-100 login-submit" :disabled="loading">
            <span v-if="loading" class="spinner-border spinner-border-sm me-2" aria-hidden="true"></span>
            {{ loading ? 'Memproses...' : 'Login' }}
          </button>
        </form>

        <p class="text-center text-secondary small mt-3 mb-0">
          Belum punya akun?
          <router-link to="/register" class="fw-semibold">Daftar sekarang</router-link>
        </p>
      </div>
    </div>
  </main>
</template>

<style scoped>
.login-wrapper {
  background-color: var(--bs-body-bg);
}

.login-input,
.login-submit {
  min-height: 44px;
}
</style>
