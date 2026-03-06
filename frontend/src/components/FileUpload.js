import React, { useState, useEffect } from 'react';
import { Modal, Upload, Button, message, Space } from 'antd';
import { UploadOutlined, InboxOutlined } from '@ant-design/icons';
import { uploadExcel } from '../services/api';

const { Dragger } = Upload;

const FileUpload = ({ visible, onCancel, onUploadSuccess, platform = 'taobao' }) => {
  const [loading, setLoading] = useState(false);
  const [fileList, setFileList] = useState([]);

  // 当Modal关闭时重置文件列表
  useEffect(() => {
    if (!visible) {
      setFileList([]);
      setLoading(false);
    }
  }, [visible]);

  const handleUpload = async () => {
    if (fileList.length === 0) {
      message.warning('请先选择文件');
      return;
    }

    const file = fileList[0].originFileObj || fileList[0];
    if (!file) {
      message.error('文件无效');
      return;
    }

    setLoading(true);
    try {
      const result = await uploadExcel(file, platform);
      message.success(`成功生成 ${result.count} 个二维码！`);
      if (onUploadSuccess) {
        onUploadSuccess(result.data);
      }
      // 上传成功后关闭Modal
      setFileList([]);
      onCancel();
    } catch (error) {
      message.error(error.response?.data?.error || '上传失败，请检查文件格式');
    } finally {
      setLoading(false);
    }
  };

  const beforeUpload = (file) => {
    const isExcel = file.type === 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' 
      || file.type === 'application/vnd.ms-excel'
      || file.name.endsWith('.xlsx')
      || file.name.endsWith('.xls');
    
    if (!isExcel) {
      message.error('只能上传 Excel 文件！');
      return false;
    }
    
    const isLt100M = file.size / 1024 / 1024 < 100;
    if (!isLt100M) {
      message.error('文件大小不能超过 100MB！');
      return false;
    }
    
    // 只允许选择一个文件，替换之前的文件
    setFileList([file]);
    return false; // 阻止自动上传
  };

  const handleRemove = () => {
    setFileList([]);
  };

  return (
    <Modal
      title="批量上传Excel文件"
      open={visible}
      onCancel={onCancel}
      footer={
        <Space>
          <Button onClick={onCancel} disabled={loading}>
            取消
          </Button>
          <Button
            type="primary"
            onClick={handleUpload}
            loading={loading}
            disabled={fileList.length === 0}
          >
            确定上传
          </Button>
        </Space>
      }
      width={600}
    >
      <div style={{ marginBottom: 16, color: '#666' }}>
        请上传包含URL列表的Excel文件，第一列应为URL地址。支持 .xlsx 和 .xls 格式，文件大小不超过 100MB。
      </div>
      <Dragger
        beforeUpload={beforeUpload}
        accept=".xlsx,.xls"
        fileList={fileList}
        onRemove={handleRemove}
        maxCount={1}
        disabled={loading}
      >
        <p className="ant-upload-drag-icon">
          <InboxOutlined style={{ fontSize: 48, color: '#1890ff' }} />
        </p>
        <p className="ant-upload-text">点击或拖拽文件到此区域上传</p>
        <p className="ant-upload-hint">
          支持单个文件上传，仅支持 Excel 文件格式，可选择文件后点击确定上传
        </p>
      </Dragger>
    </Modal>
  );
};

export default FileUpload;

