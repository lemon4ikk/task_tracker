import React, { useState, useEffect } from 'react';

import LoginModal from './LoginModal';
import RegisterModal from './RegisterModal';
import AuthenticatedPage from './AuthenticatedPage';
import UnauthenticatedPage from './UnauthenticatedPage';
import { serverUrl } from '../constants/config';

const Home = () => {
  const [isRegisterModalOpen, setIsRegisterModalOpen] = useState(false);
  const [isLoginModalOpen, setIsLoginModalOpen] = useState(false);
  const [error, setError] = useState(null);
  const [loading, setLoading] = useState(false);
  const [isLoggedIn, setIsLoggedIn] = useState(false);
  const [userName, setUserName] = useState("");

  const fetchUserData = async () => {
    const token = localStorage.getItem("access_token");
    if (!token) {
      setIsLoggedIn(false);
      return;
    }

    try {
      const response = await fetch(`${serverUrl}/api/user`, {
        method: "GET",
        headers: {
          Authorization: `Bearer ${token}`,
        },
      });

      if (response.ok) {
        const userData = await response.json();
        setUserName(userData.name || userData.email || ""); // зависит от Go API
        setIsLoggedIn(true);
      } else {
        setIsLoggedIn(false);
        setUserName("");
      }
    } catch (err) {
      console.error("Ошибка при запросе пользователя:", err);
      setIsLoggedIn(false);
      setUserName("");
    }
  };

  useEffect(() => {
    fetchUserData();
  }, []);

  const openRegisterModal = () => setIsRegisterModalOpen(true);
  const openLoginModal = () => setIsLoginModalOpen(true);
  const closeRegisterModal = () => {
    setIsRegisterModalOpen(false);
    setError(null);
  };
  const closeLoginModal = () => {
    setIsLoginModalOpen(false);
    setError(null);
  };

  const handleRegisterSubmit = async () => {
    setLoading(true);
    setError(null);
  
    try {
      // достаем данные из формы вручную
      const form = document.querySelector("#register-modal form");
      const formData = new FormData(form);
      const data = Object.fromEntries(formData.entries());
  
      // Регистрируем пользователя
      const res = await fetch(`${serverUrl}/api/user`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(data),
      });
  
      const result = await res.json();
  
      if (!res.ok) {
        const msg = result.error || result.message || "Ошибка при регистрации";
        throw new Error(msg.includes("already taken") ? "Этот email уже занят" : msg);
      }
  
      const token = result.access_token;
      if (!token) throw new Error("Токен не получен");
  
      localStorage.setItem("access_token", token);
  
      // fetch данные пользователя
      const userRes = await fetch(`${serverUrl}/api/user`, {
        headers: { "Authorization": `Bearer ${token}` },
      });
  
      if (!userRes.ok) throw new Error("Не удалось получить данные пользователя");
  
      const user = await userRes.json();
  
      setUserName(user.name || user.email || "");
      setIsLoggedIn(true);
      setIsRegisterModalOpen(false);
  
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };
  
  const handleLoginSubmit = async (event) => {
    event.preventDefault();
    setLoading(true);
    setError(null);
  
    try {
      const formData = new FormData(event.target);
      const data = Object.fromEntries(formData.entries());
  
      const res = await fetch(`${serverUrl}/api/auth/login`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(data),
      });
  
      // 1. пробуем достать токен из заголовка
      let token = res.headers.get("Authorization");
      if (token?.startsWith("Bearer ")) {
        token = token.slice(7);
      }
  
      // 2. пробуем достать JSON (если он есть)
      let jsonData = {};
      try {
        jsonData = await res.json();
      } catch (e) {
        // бывает, что body пустой → игнорируем
      }
  
      if (!res.ok) {
        throw new Error(jsonData.error || jsonData.message || "Ошибка при входе");
      }
  
      // 3. токен может быть либо в заголовке, либо в JSON
      const finalToken = token || jsonData.access_token;
      if (!finalToken) {
        throw new Error("Токен не получен");
      }
  
      // 4. сохраняем токен
      localStorage.setItem("access_token", finalToken);
  
      // 5. закрываем модалку и грузим юзера
      setIsLoginModalOpen(false);
      setIsLoggedIn(true);
  
      await fetchUserData();
  
    } catch (err) {
      console.error("Login error:", err);
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };  

  return (
    <>
      {isLoggedIn ? (
        <AuthenticatedPage userName={userName} />
      ) : (
        <UnauthenticatedPage
          openRegisterModal={openRegisterModal}
          openLoginModal={openLoginModal}
        />
      )}

      {isRegisterModalOpen && (
        <RegisterModal
          isOpen={isRegisterModalOpen}
          onClose={closeRegisterModal}
          onSubmit={handleRegisterSubmit}
          error={error}
          loading={loading}
        />
      )}

      {isLoginModalOpen && (
        <LoginModal
          isOpen={isLoginModalOpen}
          onClose={closeLoginModal}
          onSubmit={handleLoginSubmit}
          error={error}
          loading={loading}
        />
      )}
    </>
  );
};

export default Home;
