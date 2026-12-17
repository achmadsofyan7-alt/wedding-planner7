<script setup lang="ts">
import { ref, computed } from 'vue';
import { useRouter } from 'vue-router';
import { authService } from '../../services/api';
import { hashMD5 } from '../../utils/md5';

const router = useRouter();

const name = ref('');
const username = ref('');
const password = ref('');
const confirmPassword = ref('');
const showPassword = ref(false);
const showConfirmPassword = ref(false);
const loading = ref(false);
const errorMessage = ref('');

const isFormIncomplete = computed(
  () =>
    !name.value.trim() ||
    !username.value.trim() ||
    !password.value.trim() ||
    !confirmPassword.value.trim()
);

const validateForm = (): string => {
  if (isFormIncomplete.value) {
    return 'Semua kolom wajib diisi!';
  }
  const cleanUsername = username.value.trim();
  if (cleanUsername.length < 3) {
    return 'Username minimal 3 karakter.';
  }
  if (/\s/.test(cleanUsername)) {
    return 'Username tidak boleh mengandung spasi.';
  }
  if (password.value.trim().length < 6) {
    return 'Password minimal 6 karakter.';
  }
  if (password.value !== confirmPassword.value) {
    return 'Konfirmasi password tidak cocok.';
  }
  return '';
};

const handleRegister = async () => {
  const validationError = validateForm();
  if (validationError) {
    errorMessage.value = validationError;
    return;
  }

  loading.value = true;
  errorMessage.value = '';

  try {
    // Match login flow by sending MD5 hex digest over the wire.
    const hashedPassword = hashMD5(password.value.trim());

    const result = await authService.register({
      name: name.value.trim(),
      username: username.value.trim(),
      password: hashedPassword,
    });

    if (result.status === 'success') {
      if (authService.isAuthenticated()) {
        router.push('/dashboard');
      } else {
        router.push('/');
      }
    } else {
      errorMessage.value = result.message || 'Pendaftaran gagal, silakan coba lagi.';
    }
  } catch (error) {
    errorMessage.value = 'Terjadi kesalahan pada server atau koneksi jaringan.';
    console.error('[AUTH_REGISTER_ERROR] Gagal mendaftarkan akun:', error);
  } finally {
    loading.value = false;
  }
};
</script>

<template>
  <main class="min-vh-100 w-100 d-flex align-items-center justify-content-center p-3 p-sm-4 register-wrapper">
    <div class="shadcn-card w-100" style="max-width: 420px;">
      <div class="border-bottom py-3 px-4 d-flex align-items-center gap-2">
        <i class="bi bi-heart-fill text-primary fs-5" aria-hidden="true"></i>
        <span class="fw-bold text-primary fs-6">Wedding Planner</span>
      </div>

      <div class="p-4">
        <div class="mb-3">
          <h1 class="h5 fw-bold mb-1 text-dark">Buat Akun Baru</h1>
          <p class="text-secondary small mb-0">Daftarkan akun untuk mulai merencanakan pernikahan Anda.</p>
        </div>

        <div v-if="errorMessage" class="alert alert-danger py-2 px-3 small d-flex align-items-center gap-2" role="alert">
          <i class="bi bi-exclamation-circle-fill flex-shrink-0" aria-hidden="true"></i>
          <span>{{ errorMessage }}</span>
        </div>

        <form @submit.prevent="handleRegister">
          <div class="mb-3">
            <label for="register-name" class="form-label small fw-semibold text-dark mb-1">Nama Lengkap</label>
            <input
              id="register-name"
              v-model="name"
              type="text"
              class="form-control register-input"
              placeholder="Contoh: Budi & Ani"
              autocomplete="name"
              required
            >
          </div>

          <div class="mb-3">
            <label for="register-username" class="form-label small fw-semibold text-dark mb-1">Username</label>
            <input
              id="register-username"
              v-model="username"
              type="text"
              class="form-control register-input"
              placeholder="Minimal 3 karakter, tanpa spasi"
              autocomplete="username"
              required
            >
          </div>

          <div class="mb-3">
            <label for="register-password" class="form-label small fw-semibold text-dark mb-1">Password</label>
            <div class="input-group">
              <input
                id="register-password"
                v-model="password"
                :type="showPassword ? 'text' : 'password'"
                class="form-control register-input"
                placeholder="Minimal 6 karakter"
                autocomplete="new-password"
                required
              >
              <button
                type="button"
                class="btn btn-shadcn-outline register-toggle"
                :aria-label="showPassword ? 'Sembunyikan password' : 'Tampilkan password'"
                @click="showPassword = !showPassword"
              >
                <i class="bi" :class="showPassword ? 'bi-eye-slash' : 'bi-eye'" aria-hidden="true"></i>
              </button>
            </div>
          </div>

          <div class="mb-4">
            <label for="register-confirm-password" class="form-label small fw-semibold text-dark mb-1">Konfirmasi Password</label>
            <div class="input-group">
              <input
                id="register-confirm-password"
                v-model="confirmPassword"
                :type="showConfirmPassword ? 'text' : 'password'"
                class="form-control register-input"
                placeholder="Ulangi password"
                autocomplete="new-password"
                required
              >
              <button
                type="button"
                class="btn btn-shadcn-outline register-toggle"
                :aria-label="showConfirmPassword ? 'Sembunyikan konfirmasi password' : 'Tampilkan konfirmasi password'"
                @click="showConfirmPassword = !showConfirmPassword"
              >
                <i class="bi" :class="showConfirmPassword ? 'bi-eye-slash' : 'bi-eye'" aria-hidden="true"></i>
              </button>
            </div>
          </div>

          <button type="submit" class="btn btn-primary w-100 register-submit" :disabled="loading">
            <span v-if="loading" class="spinner-border spinner-border-sm me-2" aria-hidden="true"></span>
            {{ loading ? 'Mendaftarkan...' : 'Daftar' }}
          </button>
        </form>

        <p class="text-center text-secondary small mt-3 mb-0">
          Sudah punya akun?
          <router-link to="/" class="fw-semibold">Masuk di sini</router-link>
        </p>
      </div>
    </div>
  </main>
</template>

<style scoped>
.register-wrapper {
  background-color: var(--bs-body-bg);
}

.register-input,
.register-submit,
.register-toggle {
  min-height: 44px;
}
</style>
