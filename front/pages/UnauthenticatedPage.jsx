import React from 'react';
import styles from './styles.module.css';

const UnauthenticatedPage = ({ openRegisterModal, openLoginModal }) => (
  <main className={styles.main}>
    <div className={styles.container}>
      <div className={styles.content}>
        <div className={styles.text}>
          <h1>Добро пожаловать!</h1>
          <p>
            Управляй своими задачами легко и удобно.  
            Создавай списки, отмечай выполненные и двигайся к целям.
          </p>
        </div>
      </div>
      
      <div className={styles.buttons}>
        <button
          onClick={openRegisterModal}
          className={styles.button}
        >
          Регистрация
        </button>
        <button
          onClick={openLoginModal}
          className={`${styles.button} ${styles.secondary}`}
        >
          Авторизация
        </button>
      </div>
    </div>
  </main>
);

export default UnauthenticatedPage;