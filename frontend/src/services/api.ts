import axios from 'axios';

const API_BASE_URL = 'http://localhost:8080/api/v1';

// 创建 axios 实例并配置响应拦截器
const api = axios.create({
  baseURL: API_BASE_URL,
  timeout: 10000,
});

// 请求拦截器
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token');
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// 响应拦截器 - 直接返回 data
api.interceptors.response.use(
  (response) => {
    return response.data;
  },
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token');
      localStorage.removeItem('user');
      window.location.href = '/login';
    }
    return Promise.reject(error.response?.data || error.message);
  }
);

// 类型定义
export interface LoginResponse {
  token: string;
  expires_in: number;
  user_id: string;
  username: string;
  role: string;
}

export interface OAuth2URLResponse {
  auth_url: string;
  state: string;
}

export interface ModelsResponse {
  models: ModelInfo[];
  default_model: string;
}

export interface ModelInfo {
  name: string;
  provider: string;
  description: string;
  max_tokens: number;
  temperature: number;
  is_default: boolean;
}

// 认证相关 API
export const login = (username: string, password: string): Promise<LoginResponse> => {
  return api.post('/auth/login', { username, password });
};

export const iflowAuth = (app_id: string, app_secret: string): Promise<LoginResponse> => {
  return api.post('/auth/iflow', { app_id, app_secret });
};

export const oauth2Auth = (code: string, state?: string): Promise<LoginResponse> => {
  return api.post('/auth/oauth2', { code, state });
};

export const getOAuth2AuthURL = (): Promise<OAuth2URLResponse> => {
  return api.get('/auth/oauth2/url');
};

export const tokenAuth = (token: string): Promise<LoginResponse> => {
  return api.post('/auth/token', { token });
};

export const refreshToken = (refresh_token: string): Promise<any> => {
  return api.post('/auth/refresh', { refresh_token });
};

export const getUserInfo = (): Promise<any> => {
  return api.get('/auth/me');
};

// iFlow 模型相关 API
export const getModels = (): Promise<ModelsResponse> => {
  return api.get('/iflow/models');
};

export const setModel = (model: string): Promise<any> => {
  return api.post('/iflow/model', { model });
};

export default api;
