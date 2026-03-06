import React from 'react';
import { useNavigate } from 'react-router-dom';
import './Logo.css';

const Logo = () => {
  const navigate = useNavigate();

  const handleClick = () => {
    navigate('/platform/taobao');
  };

  return (
    <div className="logo-container" onClick={handleClick}>
      <div className="logo-icon">
        <svg
          width="40"
          height="40"
          viewBox="0 0 40 40"
          fill="none"
          xmlns="http://www.w3.org/2000/svg"
        >
          {/* 渐变定义 */}
          <defs>
            <linearGradient id="heartGradient" x1="0%" y1="0%" x2="100%" y2="100%">
              <stop offset="0%" style={{ stopColor: '#1890ff', stopOpacity: 1 }} />
              <stop offset="100%" style={{ stopColor: '#096dd9', stopOpacity: 1 }} />
            </linearGradient>
          </defs>
          {/* 心形主体 */}
          <path
            d="M20 33C20 33 10 24.5 10 16C10 11.5 13.5 8 18 8C19.5 8 21 8.5 22 9.5C23 8.5 24.5 8 26 8C30.5 8 34 11.5 34 16C34 24.5 24 33 20 33Z"
            fill="url(#heartGradient)"
            stroke="#1890ff"
            strokeWidth="1"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
          {/* 科技感装饰 - 中心点 */}
          <circle cx="20" cy="18" r="2.5" fill="#fff" />
          {/* 科技感装饰 - 二维码风格的小方块 */}
          <rect x="16" y="14" width="1.5" height="1.5" fill="#fff" rx="0.3" />
          <rect x="22.5" y="14" width="1.5" height="1.5" fill="#fff" rx="0.3" />
          <rect x="16" y="20.5" width="1.5" height="1.5" fill="#fff" rx="0.3" />
          <rect x="22.5" y="20.5" width="1.5" height="1.5" fill="#fff" rx="0.3" />
        </svg>
      </div>
      <div className="logo-text">
        <div className="logo-title">知心科技</div>
        <div className="logo-subtitle">QR Code System</div>
      </div>
    </div>
  );
};

export default Logo;

