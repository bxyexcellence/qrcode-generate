import React, { useState, useRef } from 'react';
import { Layout, Typography, Card, Button, Space, Popconfirm, Menu } from 'antd';
import { Routes, Route, useNavigate, useParams, useLocation, Navigate } from 'react-router-dom';
import { PlusOutlined, UploadOutlined, ReloadOutlined, DeleteOutlined, LogoutOutlined, UserOutlined } from '@ant-design/icons';
import FileUpload from './components/FileUpload';
import ManualAdd from './components/ManualAdd';
import QRCodeList from './components/QRCodeList';
import Logo from './components/Logo';
import Login from './components/Login';
import UserManagement from './components/UserManagement';
import ProtectedRoute from './components/ProtectedRoute';
import { AuthProvider, useAuth } from './contexts/AuthContext';
import './App.css';

const { Content, Sider, Header } = Layout;
const { Title } = Typography;

const platformMenuItems = [
  { key: 'taobao', label: '淘宝', path: '/platform/taobao' },
  { key: 'pinduoduo', label: '拼多多', path: '/platform/pinduoduo' },
  { key: 'kuaishou', label: '快手', path: '/platform/kuaishou' },
  { key: 'douyin', label: '抖音', path: '/platform/douyin' },
];

// 平台内容组件
function PlatformContent({ platform }) {
  const [refreshTrigger, setRefreshTrigger] = useState(0);
  const [manualAddVisible, setManualAddVisible] = useState(false);
  const [fileUploadVisible, setFileUploadVisible] = useState(false);
  const [selectedCount, setSelectedCount] = useState(0);
  const qrCodeListRef = useRef(null);

  const handleUploadSuccess = () => {
    // 触发列表刷新
    setRefreshTrigger(prev => prev + 1);
    // 关闭Modal
    setManualAddVisible(false);
    setFileUploadVisible(false);
  };

  const handleRefresh = () => {
    setRefreshTrigger(prev => prev + 1);
    if (qrCodeListRef.current && qrCodeListRef.current.refresh) {
      qrCodeListRef.current.refresh();
    }
  };

  const handleBatchDelete = () => {
    if (qrCodeListRef.current && qrCodeListRef.current.batchDelete) {
      qrCodeListRef.current.batchDelete();
    }
  };

  return (
    <>
      <Content style={{ padding: '0', width: '100%', maxWidth: '100%', display: 'flex', flexDirection: 'column' }}>
        <Card style={{ margin: '24px', marginBottom: 0 }}>
          {/* 顶部工具栏 */}
          <div style={{ 
            display: 'flex', 
            justifyContent: 'space-between', 
            alignItems: 'center',
            marginBottom: 16
          }}>
            <Title level={4} style={{ margin: 0 }}>
              {platformMenuItems.find(item => item.key === platform)?.label || '二维码列表'}
            </Title>
            <Space>
              <Button
                type="primary"
                icon={<PlusOutlined />}
                onClick={() => setManualAddVisible(true)}
              >
                新建
              </Button>
              <Button
                icon={<UploadOutlined />}
                onClick={() => setFileUploadVisible(true)}
              >
                批量上传
              </Button>
              <Popconfirm
                title="确定要批量删除选中的二维码吗？"
                description={`将删除 ${selectedCount} 个二维码，删除后将无法恢复`}
                onConfirm={handleBatchDelete}
                okText="确定"
                cancelText="取消"
                disabled={selectedCount === 0}
              >
                <Button
                  danger
                  icon={<DeleteOutlined />}
                  disabled={selectedCount === 0}
                >
                  批量删除{selectedCount > 0 ? `(${selectedCount})` : ''}
                </Button>
              </Popconfirm>
              <Button
                icon={<ReloadOutlined />}
                onClick={handleRefresh}
              >
                刷新
              </Button>
            </Space>
          </div>

          {/* 表格内容 */}
          <QRCodeList 
            refreshTrigger={refreshTrigger} 
            ref={qrCodeListRef}
            onSelectionChange={setSelectedCount}
            platform={platform}
          />
        </Card>
      </Content>

      {/* 手动添加Modal */}
      <ManualAdd
        visible={manualAddVisible}
        onCancel={() => setManualAddVisible(false)}
        onAddSuccess={handleUploadSuccess}
        platform={platform}
      />

      {/* 批量上传Modal */}
      <FileUpload
        visible={fileUploadVisible}
        onCancel={() => setFileUploadVisible(false)}
        onUploadSuccess={handleUploadSuccess}
        platform={platform}
      />
    </>
  );
}

// 主应用组件
function AppContent() {
  const navigate = useNavigate();
  const location = useLocation();
  const { isAdmin, user, logout } = useAuth();
  
  // 从当前路径获取选中的菜单项
  const getSelectedKey = () => {
    if (location.pathname === '/users') {
      return 'users';
    }
    const match = location.pathname.match(/\/platform\/([^/]+)/);
    return match ? match[1] : 'taobao';
  };

  const handleMenuClick = (e) => {
    if (e.key === 'users') {
      navigate('/users');
    } else {
      const selectedItem = platformMenuItems.find(item => item.key === e.key);
      if (selectedItem) {
        navigate(selectedItem.path);
      }
    }
  };

  // 如果是登录页面，不显示侧边栏
  if (location.pathname === '/login') {
    return <Login />;
  }

  // 构建菜单项
  const menuItems = [
    ...platformMenuItems.map(item => ({
      key: item.key,
      label: item.label,
    })),
    ...(isAdmin() ? [{
      key: 'users',
      label: '用户管理',
    }] : []),
  ];

  return (
    <Layout style={{ minHeight: '100vh', background: '#f0f2f5',width: '100vw' }}>
      <Header style={{ 
        background: '#fff', 
        padding: '0', 
        display: 'flex', 
        alignItems: 'center',
        boxShadow: '0 2px 8px rgba(0,0,0,0.1)',
        height: '64px',
        lineHeight: '64px'
      }}>
        <div style={{ width: '200px', flexShrink: 0 }}>
          <Logo />
        </div>
        <div style={{ flex: 1, display: 'flex', justifyContent: 'flex-end', paddingRight: '24px' }}>
          <Space>
            <span style={{ color: '#666' }}>欢迎，{user?.username}</span>
            <Button
              icon={<LogoutOutlined />}
              onClick={() => {
                logout();
                window.location.href = '/login';
              }}
            >
              退出
            </Button>
          </Space>
        </div>
      </Header>
      <Layout style={{ flex: 1, display: 'flex', borderTop: '1px solid #f0f0f0' }}>
        <Sider width={200} style={{ background: '#fff' }}>
          <Menu
            mode="inline"
            selectedKeys={[getSelectedKey()]}
            style={{ 
              height: '100%', 
              borderRight: 0
            }}
            items={menuItems}
            onClick={handleMenuClick}
          />
        </Sider>
        <Layout style={{flex: 1}}>
          <Routes>
          <Route path="/login" element={<Login />} />
          <Route 
            path="/" 
            element={
              <ProtectedRoute>
                <Navigate to="/platform/taobao" replace />
              </ProtectedRoute>
            } 
          />
          <Route 
            path="/platform/:platform" 
            element={
              <ProtectedRoute>
                <PlatformRoute />
              </ProtectedRoute>
            } 
          />
          <Route 
            path="/users" 
            element={
              <ProtectedRoute>
                <UserManagementRoute />
              </ProtectedRoute>
            } 
          />
        </Routes>
        </Layout>
      </Layout>
    </Layout>
  );
}

// 主应用组件（带AuthProvider）
function App() {
  return (
    <AuthProvider>
      <AppContent />
    </AuthProvider>
  );
}

// 平台路由组件
function PlatformRoute() {
  const { platform } = useParams();

  // 验证平台参数
  const validPlatforms = ['taobao', 'pinduoduo', 'kuaishou', 'douyin'];
  if (!validPlatforms.includes(platform)) {
    return <Navigate to="/platform/taobao" replace />;
  }

  return <PlatformContent platform={platform} />;
}

// 用户管理路由组件
function UserManagementRoute() {
  const { isAdmin } = useAuth();

  if (!isAdmin()) {
    return <Navigate to="/platform/taobao" replace />;
  }

  return (
    <Content style={{ padding: '24px', width: '100%', maxWidth: '100%' }}>
      <UserManagement />
    </Content>
  );
}

export default App;

