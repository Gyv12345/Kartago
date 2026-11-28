import { Navigate, Route, Routes, useLocation } from 'react-router-dom'
import { Layout, Menu, Dropdown, Button } from 'antd'
import {
  DashboardOutlined, ShoppingOutlined, AppstoreOutlined, UserOutlined,
  FileTextOutlined, GiftOutlined, UndoOutlined, StarOutlined,
  BarChartOutlined, SettingOutlined, LogoutOutlined, UserOutlined as UserIcon,
  ProfileOutlined,
} from '@ant-design/icons'
import { getToken, setToken } from './api.js'
import Login from './pages/Login.jsx'
import Dashboard from './pages/Dashboard.jsx'
import Products from './pages/Products.jsx'
import Categories from './pages/Categories.jsx'
import Orders from './pages/Orders.jsx'
import Customers from './pages/Customers.jsx'
import Coupons from './pages/Coupons.jsx'
import Returns from './pages/Returns.jsx'
import Reviews from './pages/Reviews.jsx'
import Reports from './pages/Reports.jsx'
import Settings from './pages/Settings.jsx'
import Inquiries from './pages/Inquiries.jsx'

const { Sider, Header, Content } = Layout

// unique, semantically precise icons per menu entry
const menuItems = [
  { key: '/', icon: <DashboardOutlined />, label: '工作台' },
  { key: '/products', icon: <ShoppingOutlined />, label: '商品管理' },
  { key: '/categories', icon: <AppstoreOutlined />, label: '分类管理' },
  { key: '/orders', icon: <FileTextOutlined />, label: '订单管理' },
  { key: '/customers', icon: <UserOutlined />, label: '客户管理' },
  { key: '/inquiries', icon: <ProfileOutlined />, label: '询价线索' },
  { key: '/coupons', icon: <GiftOutlined />, label: '优惠券' },
  { key: '/returns', icon: <UndoOutlined />, label: '退换货' },
  { key: '/reviews', icon: <StarOutlined />, label: '评价审核' },
  { key: '/reports', icon: <BarChartOutlined />, label: '报表' },
  { key: '/settings', icon: <SettingOutlined />, label: '设置' },
]

const TITLES = {
  '/': '工作台', '/products': '商品管理', '/categories': '分类管理',
  '/orders': '订单管理', '/customers': '客户管理', '/inquiries': '询价线索', '/coupons': '优惠券',
  '/returns': '退换货', '/reviews': '评价审核', '/reports': '报表', '/settings': '设置',
}

export default function App() {
  const authed = !!getToken()
  const location = useLocation()

  if (!authed) {
    return (
      <Routes>
        <Route path="/login" element={<Login />} />
        <Route path="*" element={<Navigate to="/login" replace />} />
      </Routes>
    )
  }

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider width={200} theme="dark">
        <div className="h-16 flex items-center justify-center gap-2 text-white">
          <div className="w-7 h-7 bg-[#D97706] flex items-center justify-center font-bold text-sm">G</div>
          <div>
            <div className="font-bold leading-tight">Kartago</div>
            <div className="text-[10px] text-white/50 leading-tight tracking-wider">OPERATIONS CONSOLE</div>
          </div>
        </div>
        <Menu
          theme="dark"
          mode="inline"
          selectedKeys={[location.pathname]}
          items={menuItems}
          onClick={({ key }) => (window.location.href = key)}
        />
      </Sider>
      <Layout>
        <Header style={{ background: '#fff', height: 48, lineHeight: '48px', padding: '0 24px', borderBottom: '1px solid #e5e7eb' }} className="flex items-center justify-between">
          <div className="text-sm font-medium text-gray-600">
            {TITLES[location.pathname] || ''}
          </div>
          <Dropdown
            menu={{
              items: [
                {
                  key: 'logout',
                  icon: <LogoutOutlined />,
                  label: '退出登录',
                  onClick: () => {
                    setToken('')
                    window.location.href = '/login'
                  },
                },
              ],
            }}
          >
            <Button type="text" size="small" icon={<UserIcon />}>admin</Button>
          </Dropdown>
        </Header>
        <Content className="p-4 bg-[#f8fafc]">
          <Routes>
            <Route path="/login" element={<Navigate to="/" replace />} />
            <Route path="/" element={<Dashboard />} />
            <Route path="/products" element={<Products />} />
            <Route path="/categories" element={<Categories />} />
            <Route path="/orders" element={<Orders />} />
            <Route path="/customers" element={<Customers />} />
                    <Route path="/inquiries" element={<Inquiries />} />
            <Route path="/coupons" element={<Coupons />} />
            <Route path="/returns" element={<Returns />} />
            <Route path="/reviews" element={<Reviews />} />
            <Route path="/reports" element={<Reports />} />
            <Route path="/settings" element={<Settings />} />
            <Route path="*" element={<Navigate to="/" replace />} />
          </Routes>
        </Content>
      </Layout>
    </Layout>
  )
}
