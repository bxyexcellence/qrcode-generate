import axios from 'axios';

// 根据环境自动选择 API URL
// 开发环境: http://localhost:8123/api (通过 .env.development 配置)
// 生产环境: /api (通过 .env.production 配置)
// 如果没有环境变量，开发环境默认使用 http://localhost:8123/api，生产环境使用 /api
const API_BASE_URL = process.env.REACT_APP_API_URL || 
  (process.env.NODE_ENV === 'production' ? '/api' : 'http://localhost:8123/api');

const api = axios.create({
	baseURL: API_BASE_URL,
});

const apiFormData = axios.create({
	baseURL: API_BASE_URL,
	headers: {
		'Content-Type': 'multipart/form-data',
	},
});

// 请求拦截器：添加Token和时间戳
api.interceptors.request.use(
	(config) => {
		// 添加Token到请求头
		const token = localStorage.getItem('token');
		if (token) {
			config.headers.Authorization = `Bearer ${token}`;
		}

		// 如果是 GET 请求，添加时间戳参数防止缓存
		if (config.method === 'get' || config.method === 'GET') {
			const timestamp = new Date().getTime();
			config.params = {
				...config.params,
				_t: timestamp, // 使用 _t 作为时间戳参数名
			};
		}
		return config;
	},
	(error) => {
		return Promise.reject(error);
	}
);

// 响应拦截器：处理Token过期和权限错误
api.interceptors.response.use(
	(response) => {
		return response;
	},
	(error) => {
		if (error.response?.status === 401) {
			// Token无效或过期，清除本地存储并跳转到登录页
			localStorage.removeItem('token');
			if (window.location.pathname !== '/login') {
				window.location.href = '/login';
			}
		} else if (error.response?.status === 403) {
			// 权限不足，提示并跳转到首页
			if (window.location.pathname !== '/platform/taobao') {
				window.location.href = '/platform/taobao';
			}
		}
		return Promise.reject(error);
	}
);

// 为apiFormData也添加Token
apiFormData.interceptors.request.use(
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

export const uploadExcel = async (file, platform = 'taobao') => {
  const formData = new FormData();
  formData.append('file', file);
  formData.append('platform', platform);
  const response = await apiFormData.post('/upload', formData);
  return response.data;
};

export const createQRCode = async (url, platform = 'taobao') => {
  const response = await api.post('/qrcodes', { url, platform });
  return response.data;
};

export const getQRCodeList = async (page = 1, pageSize = 10, platform = 'taobao') => {
  const response = await api.get('/qrcodes', {
    params: {
      page,
      pageSize,
      platform,
    },
  });
  return response.data;
};

export const getQRCodeImageUrl = (id) => {
  // 添加时间戳参数防止图片缓存
  const timestamp = new Date().getTime();
  return `${API_BASE_URL}/qrcodes/${id}/image?_t=${timestamp}`;
};

export const deleteQRCode = async (id) => {
  const response = await api.delete(`/qrcodes/${id}`);
  return response.data;
};

export const batchDeleteQRCodes = async (ids) => {
  const response = await api.delete('/qrcodes/batch', { data: { ids } });
  return response.data;
};

export const exportQRCodes = async () => {
  const response = await api.get('/qrcodes/export', {
    responseType: 'blob',
  });
  
  // 创建下载链接
  const url = window.URL.createObjectURL(new Blob([response.data]));
  const link = document.createElement('a');
  link.href = url;
  link.setAttribute('download', 'qrcodes.xlsx');
  document.body.appendChild(link);
  link.click();
  link.remove();
  window.URL.revokeObjectURL(url);
  
  return response.data;
};

// 认证相关API
export const login = async (username, password) => {
  const response = await api.post('/auth/login', { username, password });
  return response.data;
};

export const register = async (username, password) => {
  const response = await api.post('/auth/register', { username, password });
  return response.data;
};

export const getCurrentUser = async () => {
  const response = await api.get('/user');
  return response.data;
};

// 用户管理相关API（需要管理员权限）
export const getUserList = async (page = 1, pageSize = 10) => {
  const response = await api.get('/users', {
    params: {
      page,
      pageSize,
    },
  });
  return response.data;
};

export const deleteUser = async (id) => {
  const response = await api.delete(`/users/${id}`);
  return response.data;
};

export const updateUserStatus = async (id, status) => {
  const response = await api.put(`/users/${id}/status`, { status });
  return response.data;
};

export const createUser = async (username, password, role = 'user') => {
  const response = await api.post('/users', { username, password, role });
  return response.data;
};

export const updateUser = async (id, data) => {
  const response = await api.put(`/users/${id}`, data);
  return response.data;
};

