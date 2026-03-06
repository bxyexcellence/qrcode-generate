import React, { useEffect, useState } from 'react';
import { Table, Button, message, Popconfirm, Tag, Space, Card, Typography, Modal, Form, Input, Select } from 'antd';
import { DeleteOutlined, ReloadOutlined, CheckCircleOutlined, StopOutlined, PlusOutlined, EditOutlined } from '@ant-design/icons';
import { getUserList, deleteUser, updateUserStatus, createUser, updateUser } from '../services/api';
import { useAuth } from '../contexts/AuthContext';

const { Title } = Typography;

const UserManagement = () => {
  const [data, setData] = useState([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [editModalVisible, setEditModalVisible] = useState(false);
  const [editingUser, setEditingUser] = useState(null);
  const [form] = Form.useForm();
  const [editForm] = Form.useForm();
  const { user: currentUser, isAdmin } = useAuth();
  const [pagination, setPagination] = useState({
    current: 1,
    pageSize: 10,
    total: 0,
  });

  const fetchData = async (page = pagination.current, pageSize = pagination.pageSize) => {
    setLoading(true);
    try {
      const result = await getUserList(page, pageSize);
      setData(result.data || []);
      setPagination({
        current: result.page || page,
        pageSize: result.pageSize || pageSize,
        total: result.total || 0,
      });
    } catch (error) {
      message.error(error.response?.data?.error || '获取用户列表失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchData(1, pagination.pageSize);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const handleTableChange = (newPagination) => {
    fetchData(newPagination.current, newPagination.pageSize);
  };

  const handleDelete = async (record) => {
    try {
      await deleteUser(record.id);
      message.success('删除成功');
      fetchData(pagination.current, pagination.pageSize);
    } catch (error) {
      message.error(error.response?.data?.error || '删除失败');
    }
  };

  const handleStatusChange = async (record, newStatus) => {
    try {
      await updateUserStatus(record.id, newStatus);
      const statusText = newStatus === 'active' ? '启用' : '禁用';
      message.success(`${statusText}成功`);
      fetchData(pagination.current, pagination.pageSize);
    } catch (error) {
      message.error(error.response?.data?.error || '操作失败');
    }
  };

  const handleCreateUser = async (values) => {
    try {
      await createUser(values.username, values.password, values.role);
      message.success('用户创建成功');
      setModalVisible(false);
      form.resetFields();
      fetchData(pagination.current, pagination.pageSize);
    } catch (error) {
      message.error(error.response?.data?.error || '创建用户失败');
    }
  };

  const handleEdit = (record) => {
    setEditingUser(record);
    editForm.setFieldsValue({
      username: record.username,
      password: '',
      role: record.role,
    });
    setEditModalVisible(true);
  };

  const handleUpdateUser = async (values) => {
    if (!editingUser) return;

    try {
      const updateData = {};
      if (values.username !== editingUser.username) {
        updateData.username = values.username;
      }
      if (values.password) {
        updateData.password = values.password;
      }
      // 只有管理员可以修改角色
      if (isAdmin() && values.role !== editingUser.role) {
        updateData.role = values.role;
      }

      await updateUser(editingUser.id, updateData);
      message.success('用户更新成功');
      setEditModalVisible(false);
      setEditingUser(null);
      editForm.resetFields();
      fetchData(pagination.current, pagination.pageSize);
    } catch (error) {
      message.error(error.response?.data?.error || '更新用户失败');
    }
  };

  const columns = [
    {
      title: '用户名',
      dataIndex: 'username',
      key: 'username',
      width: 150,
    },
    {
      title: '角色',
      dataIndex: 'role',
      key: 'role',
      width: 100,
      render: (role) => {
        let color = 'blue';
        let text = '普通用户';
        if (role === 'super_admin') {
          color = 'purple';
          text = '超级管理员';
        } else if (role === 'admin') {
          color = 'red';
          text = '管理员';
        }
        return <Tag color={color}>{text}</Tag>;
      },
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 100,
      render: (status) => (
        <Tag color={status === 'active' ? 'green' : 'red'}>
          {status === 'active' ? '启用' : '禁用'}
        </Tag>
      ),
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 180,
    },
    {
      title: '操作',
      key: 'action',
      width: 250,
      render: (_, record) => {
        // 普通用户只能编辑自己的信息
        const canEdit = isAdmin() || record.id === currentUser?.id;
        // admin超级管理员不能编辑、禁用、删除
        const isSuperAdmin = record.username === 'admin';
        return (
        <Space>
          <Button
            size="small"
            icon={<EditOutlined />}
            onClick={() => handleEdit(record)}
            disabled={!canEdit || isSuperAdmin}
          >
            编辑
          </Button>
          {isAdmin() && !isSuperAdmin && (record.status === 'active' ? (
            <Popconfirm
              title="确定要禁用该用户吗？"
              description="禁用后该用户将无法登录"
              onConfirm={() => handleStatusChange(record, 'disabled')}
              okText="确定"
              cancelText="取消"
            >
              <Button
                size="small"
                icon={<StopOutlined />}
                danger
              >
                禁用
              </Button>
            </Popconfirm>
          ) : (
            <Popconfirm
              title="确定要启用该用户吗？"
              onConfirm={() => handleStatusChange(record, 'active')}
              okText="确定"
              cancelText="取消"
            >
              <Button
                size="small"
                icon={<CheckCircleOutlined />}
                type="primary"
              >
                启用
              </Button>
            </Popconfirm>
          ))}
          {isAdmin() && !isSuperAdmin && record.role !== 'admin' && (
            <Popconfirm
              title="确定要删除该用户吗？"
              description="删除后将无法恢复"
              onConfirm={() => handleDelete(record)}
              okText="确定"
              cancelText="取消"
            >
              <Button
                size="small"
                danger
                icon={<DeleteOutlined />}
              >
                删除
              </Button>
            </Popconfirm>
          )}
        </Space>
        );
      },
    },
  ];

  return (
    <Card>
      <div style={{ 
        display: 'flex', 
        justifyContent: 'space-between', 
        alignItems: 'center',
        marginBottom: 16
      }}>
        <Title level={4} style={{ margin: 0 }}>用户管理</Title>
        <Space>
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => setModalVisible(true)}
          >
            新建用户
          </Button>
          <Button
            icon={<ReloadOutlined />}
            onClick={() => fetchData(pagination.current, pagination.pageSize)}
          >
            刷新
          </Button>
        </Space>
      </div>

      <Table
        columns={columns}
        dataSource={data}
        rowKey="id"
        loading={loading}
        pagination={{
          current: pagination.current,
          pageSize: pagination.pageSize,
          total: pagination.total,
          showSizeChanger: true,
          showTotal: (total) => `共 ${total} 条记录`,
          pageSizeOptions: ['10', '20', '50', '100'],
        }}
        onChange={handleTableChange}
        scroll={{
          x: 'max-content',
        }}
      />

      <Modal
        title="新建用户"
        open={modalVisible}
        onCancel={() => {
          setModalVisible(false);
          form.resetFields();
        }}
        footer={null}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={handleCreateUser}
          autoComplete="off"
        >
          <Form.Item
            name="username"
            label="用户名"
            rules={[
              { required: true, message: '请输入用户名' },
              { min: 3, message: '用户名至少需要3个字符' },
            ]}
          >
            <Input placeholder="请输入用户名" />
          </Form.Item>

          <Form.Item
            name="password"
            label="密码"
            rules={[
              { required: true, message: '请输入密码' },
            ]}
          >
            <Input.Password placeholder="请输入密码" />
          </Form.Item>

          <Form.Item
            name="role"
            label="角色"
            initialValue="user"
            rules={[{ required: true, message: '请选择角色' }]}
          >
            <Select>
              <Select.Option value="user">普通用户</Select.Option>
              <Select.Option value="admin">管理员</Select.Option>
            </Select>
          </Form.Item>

          <Form.Item style={{ marginBottom: 0, textAlign: 'right' }}>
            <Space>
              <Button onClick={() => {
                setModalVisible(false);
                form.resetFields();
              }}>
                取消
              </Button>
              <Button type="primary" htmlType="submit">
                创建
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title="编辑用户"
        open={editModalVisible}
        onCancel={() => {
          setEditModalVisible(false);
          setEditingUser(null);
          editForm.resetFields();
        }}
        footer={null}
      >
        <Form
          form={editForm}
          layout="vertical"
          onFinish={handleUpdateUser}
          autoComplete="off"
        >
          <Form.Item
            name="username"
            label="用户名"
            rules={[
              { required: true, message: '请输入用户名' },
              { min: 3, message: '用户名至少需要3个字符' },
            ]}
          >
            <Input placeholder="请输入用户名" />
          </Form.Item>

          <Form.Item
            name="password"
            label="密码"
            rules={[]}
            extra="留空则不修改密码"
          >
            <Input.Password placeholder="留空则不修改密码" />
          </Form.Item>

          {isAdmin() && (
            <Form.Item
              name="role"
              label="角色"
              rules={[{ required: true, message: '请选择角色' }]}
            >
              <Select>
                <Select.Option value="user">普通用户</Select.Option>
                <Select.Option value="admin">管理员</Select.Option>
              </Select>
            </Form.Item>
          )}

          <Form.Item style={{ marginBottom: 0, textAlign: 'right' }}>
            <Space>
              <Button onClick={() => {
                setEditModalVisible(false);
                setEditingUser(null);
                editForm.resetFields();
              }}>
                取消
              </Button>
              <Button type="primary" htmlType="submit">
                保存
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>
    </Card>
  );
};

export default UserManagement;

