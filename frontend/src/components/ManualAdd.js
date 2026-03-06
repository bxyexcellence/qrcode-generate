import React, { useState, useEffect } from 'react';
import { Modal, Input, Button, Form, message } from 'antd';
import { LinkOutlined } from '@ant-design/icons';
import { createQRCode } from '../services/api';

const ManualAdd = ({ visible, onCancel, onAddSuccess, platform = 'taobao' }) => {
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (visible) {
      form.resetFields();
    }
  }, [visible, form]);

  const handleSubmit = async (values) => {
    setLoading(true);
    try {
      const result = await createQRCode(values.url, platform);
      message.success('二维码生成成功！');
      form.resetFields();
      if (onAddSuccess) {
        onAddSuccess(result.data);
      }
    } catch (error) {
      message.error(error.response?.data?.error || '生成失败，请检查URL格式');
    } finally {
      setLoading(false);
    }
  };

  const validateURL = (_, value) => {
    if (!value) {
      return Promise.reject(new Error('请输入URL'));
    }
    // 简单的URL格式验证
    try {
      new URL(value);
      return Promise.resolve();
    } catch {
      // 如果不是完整URL，尝试添加http://
      if (value.startsWith('http://') || value.startsWith('https://')) {
        return Promise.reject(new Error('请输入有效的URL'));
      }
      // 允许用户输入不完整的URL，后端会处理
      return Promise.resolve();
    }
  };

  return (
    <Modal
      title="手动添加URL"
      open={visible}
      onCancel={onCancel}
      footer={null}
      width={600}
    >
      <div style={{ marginBottom: 16, color: '#666' }}>
        输入单个URL地址，快速生成二维码。支持完整URL（如 https://www.example.com）或不带协议的URL（如 www.example.com）。
      </div>
      <Form
        form={form}
        onFinish={handleSubmit}
        layout="vertical"
      >
        <Form.Item
          name="url"
          label="URL地址"
          rules={[{ validator: validateURL }]}
        >
          <Input
            placeholder="请输入URL地址，例如：https://www.example.com 或 www.example.com"
            prefix={<LinkOutlined />}
            size="large"
          />
        </Form.Item>
        <Form.Item style={{ marginBottom: 0, textAlign: 'right' }}>
          <Button onClick={onCancel} style={{ marginRight: 8 }}>
            取消
          </Button>
          <Button
            type="primary"
            htmlType="submit"
            loading={loading}
          >
            生成二维码
          </Button>
        </Form.Item>
      </Form>
    </Modal>
  );
};

export default ManualAdd;

