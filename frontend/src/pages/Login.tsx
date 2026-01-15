import React, { useState, useEffect } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { Card, Tabs, Form, Input, Button, message, Spin } from 'antd';
import { UserOutlined, LockOutlined, ApiOutlined, KeyOutlined, CheckCircleOutlined } from '@ant-design/icons';
import { login, iflowAuth, tokenAuth, oauth2Auth, getOAuth2AuthURL } from '../services/api';

const Login: React.FC = () => {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const [loading, setLoading] = useState(false);
  const [oauth2Loading, setOAuth2Loading] = useState(false);

  // 检查是否有 OAuth2 回调
  useEffect(() => {
    const code = searchParams.get('code');
    const state = searchParams.get('state');

    if (code) {
      // 有授权码，进行 OAuth2 登录
      handleOAuth2Callback(code, state);
    }
  }, [searchParams]);

  // 处理 OAuth2 回调
  const handleOAuth2Callback = async (code: string, state: string | null) => {
    setOAuth2Loading(true);
    try {
      const response = await oauth2Auth(code, state || undefined);
      localStorage.setItem('token', response.token);
      localStorage.setItem('user', JSON.stringify({
        user_id: response.user_id,
        username: response.username,
        role: response.role,
      }));
      // 移除 URL 中的查询参数
      navigate('/', { replace: true });
      message.success('OAuth2 登录成功');
    } catch (error: any) {
      message.error(error.message || 'OAuth2 登录失败');
    } finally {
      setOAuth2Loading(false);
    }
  };

  // 跳转到 iFlow 授权页面
  const handleOAuth2Login = async () => {
    setOAuth2Loading(true);
    try {
      const response = await getOAuth2AuthURL();
      window.location.href = response.auth_url;
    } catch (error: any) {
      message.error(error.message || '获取授权URL失败');
    } finally {
      setOAuth2Loading(false);
    }
  };

  // 账号密码登录
  const onFinish = async (values: any) => {
    setLoading(true);
    try {
      const response = await login(values.username, values.password);
      localStorage.setItem('token', response.token);
      localStorage.setItem('user', JSON.stringify({
        user_id: response.user_id,
        username: response.username,
        role: response.role,
      }));
      message.success('登录成功');
      navigate('/');
    } catch (error: any) {
      message.error(error.message || '登录失败');
    } finally {
      setLoading(false);
    }
  };

  // iFlow App 认证
  const onIflowFinish = async (values: any) => {
    setLoading(true);
    try {
      const response = await iflowAuth(values.app_id, values.app_secret);
      localStorage.setItem('token', response.token);
      localStorage.setItem('user', JSON.stringify({
        user_id: response.user_id,
        username: response.username,
        role: response.role,
      }));
      message.success('iFlow 认证成功');
      navigate('/');
    } catch (error: any) {
      message.error(error.message || 'iFlow 认证失败');
    } finally {
      setLoading(false);
    }
  };

  // Token 免登认证
  const onTokenFinish = async (values: any) => {
    setLoading(true);
    try {
      const response = await tokenAuth(values.token);
      localStorage.setItem('token', response.token);
      localStorage.setItem('user', JSON.stringify({
        user_id: response.user_id,
        username: response.username,
        role: response.role,
      }));
      message.success('Token 认证成功');
      navigate('/');
    } catch (error: any) {
      message.error(error.message || 'Token 认证失败');
    } finally {
      setLoading(false);
    }
  };

  // 如果正在处理 OAuth2 回调，显示加载状态
  if (oauth2Loading) {
    return (
      <div style={{
        minHeight: '100vh',
        display: 'flex',
        justifyContent: 'center',
        alignItems: 'center',
        background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
      }}>
        <Card style={{ textAlign: 'center', padding: '40px' }}>
          <Spin size="large" />
          <div style={{ marginTop: '20px', fontSize: '16px', color: '#666' }}>
            正在登录中...
          </div>
        </Card>
      </div>
    );
  }

  return (
    <div style={{
      minHeight: '100vh',
      display: 'flex',
      justifyContent: 'center',
      alignItems: 'center',
      background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
    }}>
      <Card
        title={
          <div style={{ textAlign: 'center', fontSize: '24px', fontWeight: 'bold' }}>
            Genyin 智能分析平台
          </div>
        }
        style={{ width: 400, boxShadow: '0 8px 32px rgba(0,0,0,0.1)' }}
      >
        <Tabs
          defaultActiveKey="1"
          centered
          items={[
            {
              key: '1',
              label: '账号登录',
              icon: <UserOutlined />,
              children: (
                <Form
                  name="normal_login"
                  onFinish={onFinish}
                  autoComplete="off"
                >
                  <Form.Item
                    name="username"
                    rules={[{ required: true, message: '请输入用户名!' }]}
                  >
                    <Input
                      prefix={<UserOutlined className="site-form-item-icon" />}
                      placeholder="用户名"
                    />
                  </Form.Item>

                  <Form.Item
                    name="password"
                    rules={[{ required: true, message: '请输入密码!' }]}
                  >
                    <Input.Password
                      prefix={<LockOutlined className="site-form-item-icon" />}
                      placeholder="密码"
                    />
                  </Form.Item>

                  <Form.Item>
                    <Button type="primary" htmlType="submit" loading={loading} block>
                      登录
                    </Button>
                  </Form.Item>
                </Form>
              ),
            },
            {
              key: '2',
              label: 'iFlow App',
              icon: <ApiOutlined />,
              children: (
                <Form
                  name="iflow_auth"
                  onFinish={onIflowFinish}
                  autoComplete="off"
                >
                  <Form.Item
                    name="app_id"
                    rules={[{ required: true, message: '请输入 App ID!' }]}
                  >
                    <Input
                      prefix={<ApiOutlined />}
                      placeholder="App ID"
                    />
                  </Form.Item>

                  <Form.Item
                    name="app_secret"
                    rules={[{ required: true, message: '请输入 App Secret!' }]}
                  >
                    <Input.Password
                      prefix={<KeyOutlined />}
                      placeholder="App Secret"
                    />
                  </Form.Item>

                  <Form.Item>
                    <Button type="primary" htmlType="submit" loading={loading} block>
                      iFlow 认证
                    </Button>
                  </Form.Item>
                </Form>
              ),
            },
            {
              key: '3',
              label: 'OAuth2',
              icon: <CheckCircleOutlined />,
              children: (
                <div style={{ padding: '20px 0', textAlign: 'center' }}>
                  <div style={{ marginBottom: '20px', color: '#666' }}>
                    点击下方按钮跳转到 iFlow 授权页面
                  </div>
                  <Button
                    type="primary"
                    onClick={handleOAuth2Login}
                    loading={oauth2Loading}
                    block
                    size="large"
                    icon={<CheckCircleOutlined />}
                  >
                    跳转 iFlow 授权
                  </Button>
                  <div style={{ marginTop: '20px', fontSize: '12px', color: '#999' }}>
                    安全的官方 OAuth2 授权码认证
                  </div>
                </div>
              ),
            },
            {
              key: '4',
              label: 'Token 免登',
              icon: <KeyOutlined />,
              children: (
                <Form
                  name="token_auth"
                  onFinish={onTokenFinish}
                  autoComplete="off"
                >
                  <Form.Item
                    name="token"
                    rules={[{ required: true, message: '请输入 Token!' }]}
                  >
                    <Input.TextArea
                      placeholder="iFlow Token"
                      rows={4}
                    />
                  </Form.Item>

                  <Form.Item>
                    <Button type="primary" htmlType="submit" loading={loading} block>
                      Token 认证
                    </Button>
                  </Form.Item>

                  <div style={{ fontSize: '12px', color: '#999', textAlign: 'center' }}>
                    使用 GenerateUserSessionToken 生成的 Token
                  </div>
                </Form>
              ),
            },
          ]}
        />
      </Card>
    </div>
  );
};

export default Login;