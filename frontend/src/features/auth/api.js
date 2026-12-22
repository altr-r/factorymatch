// C.1 Registration and Login API calls.
import { request } from '../../services/api.js'

export function login(email, password) {
  return request("/api/auth/login", {
    method: "POST",
    body: { email, password },
    auth: false,
  });
}

export function register({ name, email, password, role }) {
  return request("/api/auth/register", {
    method: "POST",
    body: { name, email, password, role },
    auth: false,
  });
}

export function logout() {
  return request("/api/auth/logout", { method: "POST" });
}

export function getCurrentUser() {
  return request("/api/auth/me");
}

export function forgotPassword(email) {
  return request("/api/auth/forgot-password", { method: "POST", body: { email }, auth: false });
}

export function resetPassword(token, password) {
  return request("/api/auth/reset-password", { method: "POST", body: { token, password }, auth: false });
}

export function updateCurrentUser(name) {
  return request("/api/auth/me", { method: "PATCH", body: { name } });
}

export function getAccountStatus() {
  return request("/api/auth/me/status");
}
