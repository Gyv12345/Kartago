import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import { ConfigProvider, App as AntApp, theme } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import './index.css'
import App from './App.jsx'

// Data-dense operations console theme (skill recommendation:
// #1E40AF primary, compact radii, Fira Sans/Fira Code).
createRoot(document.getElementById('root')).render(
  <StrictMode>
    <ConfigProvider
      locale={zhCN}
      theme={{
        algorithm: theme.defaultAlgorithm,
        token: {
          colorPrimary: '#1E40AF',
          colorInfo: '#1E40AF',
          colorSuccess: '#059669',
          colorWarning: '#D97706',
          colorError: '#DC2626',
          colorBgLayout: '#f8fafc',
          borderRadius: 4,
          fontSize: 13,
          fontFamily: '"Fira Sans", -apple-system, "PingFang SC", "Microsoft YaHei", sans-serif',
        },
        components: {
          Table: { headerBg: '#f1f5f9', headerColor: '#334155', cellPaddingBlock: 10 },
          Card: { paddingLG: 16 },
          Menu: { itemHeight: 36 },
          Statistic: { contentFontSize: 24 },
        },
      }}
    >
      <AntApp>
        <BrowserRouter>
          <App />
        </BrowserRouter>
      </AntApp>
    </ConfigProvider>
  </StrictMode>,
)
