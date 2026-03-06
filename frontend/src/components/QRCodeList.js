import React, { useEffect, useState, useImperativeHandle, forwardRef } from 'react';
import { Table, Image, message, Button, Popconfirm, Tooltip } from 'antd';
import { DeleteOutlined } from '@ant-design/icons';
import { getQRCodeList, getQRCodeImageUrl, deleteQRCode, batchDeleteQRCodes } from '../services/api';

const QRCodeList = forwardRef(({ refreshTrigger, onSelectionChange, platform = 'taobao' }, ref) => {
  const [data, setData] = useState([]);
  const [loading, setLoading] = useState(false);
  const [selectedRowKeys, setSelectedRowKeys] = useState([]);
  const [pagination, setPagination] = useState({
    current: 1,
    pageSize: 10,
    total: 0,
  });

  const fetchData = async (page = pagination.current, pageSize = pagination.pageSize) => {
    setLoading(true);
    try {
      const result = await getQRCodeList(page, pageSize, platform);
      setData(result.data || []);
      setPagination({
        current: result.page || page,
        pageSize: result.pageSize || pageSize,
        total: result.total || 0,
      });
    } catch (error) {
      message.error('获取二维码列表失败');
    } finally {
      setLoading(false);
    }
  };

  useImperativeHandle(ref, () => ({
    refresh: fetchData,
    batchDelete: handleBatchDelete,
    getSelectedCount: () => selectedRowKeys.length,
  }));

  useEffect(() => {
    // 刷新时重置到第一页
    setPagination(prev => ({ ...prev, current: 1 }));
    fetchData(1, pagination.pageSize);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [refreshTrigger, platform]);

  const handleTableChange = (newPagination) => {
    fetchData(newPagination.current, newPagination.pageSize);
  };

  const handleDelete = async (record) => {
    try {
      await deleteQRCode(record.id);
      message.success('删除成功');
      setSelectedRowKeys([]);
      // 刷新当前页
      fetchData(pagination.current, pagination.pageSize);
    } catch (error) {
      message.error(error.response?.data?.error || '删除失败');
    }
  };

  const handleBatchDelete = async () => {
    if (selectedRowKeys.length === 0) {
      message.warning('请选择要删除的二维码');
      return;
    }

    try {
      const result = await batchDeleteQRCodes(selectedRowKeys);
      message.success(`成功删除 ${result.deleted_count || selectedRowKeys.length} 个二维码`);
      setSelectedRowKeys([]);
      if (onSelectionChange) {
        onSelectionChange(0);
      }
      // 刷新当前页
      fetchData(pagination.current, pagination.pageSize);
    } catch (error) {
      message.error(error.response?.data?.error || '批量删除失败');
    }
  };


  const rowSelection = {
    selectedRowKeys,
    onChange: (selectedKeys) => {
      setSelectedRowKeys(selectedKeys);
      if (onSelectionChange) {
        onSelectionChange(selectedKeys.length);
      }
    },
  };

  const columns = [
    {
      title: 'URL',
      dataIndex: 'url',
      key: 'url',
      width: 400,
      render: (text) => (
        <Tooltip 
          title={text} 
          placement="top"
          overlayStyle={{ maxWidth: '600px', wordBreak: 'break-all' }}
          overlayInnerStyle={{ maxWidth: '600px', whiteSpace: 'pre-wrap' }}
        >
          <a 
            href={text} 
            target="_blank" 
            rel="noopener noreferrer"
            style={{
              display: '-webkit-box',
              WebkitLineClamp: 3,
              WebkitBoxOrient: 'vertical',
              overflow: 'hidden',
              textOverflow: 'ellipsis',
              wordBreak: 'break-all',
              lineHeight: '1.5',
              maxHeight: '4.5em',
            }}
          >
            {text}
          </a>
        </Tooltip>
      ),
    },
    {
      title: '二维码',
      key: 'qrcode',
      width: 300,
      align: 'center',
      render: (_, record) => (
        <div style={{ display: 'flex', justifyContent: 'center', alignItems: 'center' }}>
          <Image
            src={getQRCodeImageUrl(record.id)}
            alt="QR Code"
            width={200}
            height={200}
            preview={{
              mask: '预览',
              maskClassName: 'qrcode-preview-mask',
            }}
            fallback="data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAMIAAADDCAYAAADQvc6UAAABRWlDQ1BJQ0MgUHJvZmlsZQAAKJFjYGASSSwoyGFhYGDIzSspCnJ3UoiIjFJgf8LAwSDCIMogwMCcmFxc4BgQ4ANUwgCjUcG3awyMIPqyLsis7PPOq3QdDFcvjV3jOD1boQVTPQrgSkktTgbSf4A4LbmgqISBgTEFyFYuLykAsTuAbJEioKOA7DkgdjqEvQHEToKwj4DVhAQ5A9k3gGyB5IxEoBmML4BsnSQk8XQkNtReEOBxcfXxUQg1Mjc0dyHgXNJBSWpFCYh2zi+oLMpMzyhRcASGUqqCZ16yno6CkYGRAQMDKMwhqj/fAIcloxgHQqxAjIHBEugw5sUIsSQpBobtQPdLciLEVJYzMPBHMDBsayhILEqEO4DxG0txmrERhM29nYGBddr//5/DGRjYNRkY/l7////39v///y4Dmn+LgeHANwDrkl1AuO+pmgAAADhlWElmTU0AKgAAAAgAAYdpAAQAAAABAAAAGgAAAAAAAqACAAQAAAABAAAAwqADAAQAAAABAAAAwwAAAAD9b/HnAAAHlklEQVR4Ae3dP3Ik1RnG4W+FgYxN"
          />
        </div>
      ),
    },
    {
      title: '创建人',
      dataIndex: 'creator_username',
      key: 'creator_username',
      width: 120,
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
      width: 120,
      render: (_, record) => (
        <Popconfirm
          title="确定要删除这个二维码吗？"
          description="删除后将无法恢复"
          onConfirm={() => handleDelete(record)}
          okText="确定"
          cancelText="取消"
        >
          <Button
            type="link"
            danger
            icon={<DeleteOutlined />}
            style={{ padding: '0 8px' }}
          >
            删除
          </Button>
        </Popconfirm>
      ),
    },
  ];

  return (
    <Table
      rowSelection={rowSelection}
      columns={columns}
      dataSource={data}
      rowKey="id"
      loading={loading}
      scroll={{
        x: 'max-content',
        y: 'calc(100vh - 270px)',
      }}
      pagination={{
        current: pagination.current,
        pageSize: pagination.pageSize,
        total: pagination.total,
        showSizeChanger: true,
        showTotal: (total) => `共 ${total} 条记录`,
        pageSizeOptions: ['10', '20', '50', '100'],
      }}
      onChange={handleTableChange}
    />
  );
});

QRCodeList.displayName = 'QRCodeList';

export default QRCodeList;

