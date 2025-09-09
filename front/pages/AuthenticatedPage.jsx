"use client";

import React, { useState, useEffect } from "react";
import styles from "./auth.module.css";
import { serverUrl } from "../constants/config";
import { useRouter } from "next/navigation";
import Task from "./Task";

const AuthenticatedPage = ({ userName }) => {
  const [tasks, setTasks] = useState({ completed: [], pending: [] });
  const [newTaskTitle, setNewTaskTitle] = useState("");
  const [loading, setLoading] = useState(true);
  const [clientMounted, setClientMounted] = useState(false);

  const router = useRouter();

  useEffect(() => setClientMounted(true), []);

  useEffect(() => {
    if (!clientMounted) return;

    const token = localStorage.getItem("access_token");
    if (!token) {
      router.replace("/");
    }
  }, [clientMounted, router]);

  const getAccessToken = () => {
    if (!clientMounted) return null;
    return localStorage.getItem("access_token");
  };

  const authFetch = async (url, options = {}) => {
    const token = getAccessToken();
    if (!token) return null;

    const res = await fetch(url, {
      ...options,
      headers: {
        ...(options.headers || {}),
        Authorization: `Bearer ${token}`,
        "Content-Type": options.body ? "application/json" : undefined,
      },
    });

    if (res.status === 401) {
      handleLogout();
      return null;
    }

    return res;
  };

  const handleLogout = () => {
    localStorage.removeItem("access_token");
    setTasks({ completed: [], pending: [] });
    window.location.href = "/";
  };

  const normalizeTask = (t) => ({
    id: t.id,
    title: t.title || "Без заголовка",
    text: t.text || t.description || "",
    completed: t.status === "completed",
    status: t.status || "pending",
  });

  const fetchTasks = async () => {
    setLoading(true);
    try {
      const response = await authFetch(`${serverUrl}/api/tasks`, { method: "GET" });
      if (!response?.ok) throw new Error("Ошибка при загрузке задач");
      const data = await response.json();

      const completed = [];
      const pending = [];
      data.forEach((t) => {
        const task = normalizeTask(t);
        if (task.completed) completed.push(task);
        else pending.push(task);
      });

      setTasks({ completed, pending });
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (clientMounted) fetchTasks();
  }, [clientMounted]);

  const handleAddTask = async () => {
    if (!newTaskTitle.trim()) return;

    try {
      const response = await authFetch(`${serverUrl}/api/tasks`, {
        method: "POST",
        body: JSON.stringify({ title: newTaskTitle.trim() }),
      });

      if (!response?.ok) throw new Error("Ошибка при добавлении задачи");
      const data = await response.json();
      const newTask = normalizeTask(data);

      setTasks((prev) => ({
        ...prev,
        pending: [...prev.pending, newTask],
      }));

      setNewTaskTitle("");
    } catch (err) {
      console.error(err);
    }
  };

  const handleTaskUpdate = async (updatedTask) => {
    try {
      const response = await authFetch(`${serverUrl}/api/tasks/${updatedTask.id}`, {
        method: "PATCH",
        body: JSON.stringify({
          title: updatedTask.title,
          text: updatedTask.text,
          status: updatedTask.completed ? "completed" : "pending",
        }),
      });

      if (!response?.ok) throw new Error("Ошибка при обновлении задачи");

      const task = normalizeTask(updatedTask);

      setTasks((prev) => {
        const newState = { completed: [], pending: [] };
        [...prev.completed, ...prev.pending].forEach((t) => {
          if (t.id !== task.id) {
            if (t.completed) newState.completed.push(t);
            else newState.pending.push(t);
          }
        });

        if (task.completed) newState.completed.push(task);
        else newState.pending.push(task);

        return newState;
      });
    } catch (err) {
      console.error(err);
    }
  };

  const handleTaskDelete = async (taskId) => {
    try {
      const response = await authFetch(`${serverUrl}/api/tasks/${taskId}`, { method: "DELETE" });
      if (!response?.ok) throw new Error("Ошибка при удалении задачи");

      setTasks((prev) => ({
        completed: prev.completed.filter((t) => t.id !== taskId),
        pending: prev.pending.filter((t) => t.id !== taskId),
      }));
    } catch (err) {
      console.error(err);
    }
  };

  if (!clientMounted) return null;
  if (loading) return <p className={styles.loading}>Загрузка задач...</p>;

  return (
    <main className={styles.main}>
      <header className={styles.header}>
        <h1 className={styles.title}>Добро пожаловать, {userName}!</h1>
        <button className={styles.logoutButton} onClick={handleLogout}>
          Выйти
        </button>
      </header>

      <section className={styles.addTaskContainer}>
        <input
          type="text"
          value={newTaskTitle}
          onChange={(e) => setNewTaskTitle(e.target.value)}
          placeholder="Введите новую задачу"
          className={styles.input}
        />
        <button onClick={handleAddTask} className={styles.addButton}>
          Добавить
        </button>
      </section>

      <div className={styles.container}>
        <section className={styles.taskSection}>
          <h2 className={styles.sectionTitle}>Невыполненные</h2>
          {tasks.pending.length === 0 ? (
            <p className={styles.empty}>Нет задач</p>
          ) : (
            <div className={styles.taskList}>
              {tasks.pending.map((task) => (
                <Task
                  key={task.id}
                  task={task}
                  onUpdate={handleTaskUpdate}
                  onDelete={handleTaskDelete}
                />
              ))}
            </div>
          )}
        </section>

        <section className={styles.taskSection}>
          <h2 className={styles.sectionTitle}>Выполненные</h2>
          {tasks.completed.length === 0 ? (
            <p className={styles.empty}>Пока пусто</p>
          ) : (
            <div className={styles.taskList}>
              {tasks.completed.map((task) => (
                <Task
                  key={task.id}
                  task={task}
                  onUpdate={handleTaskUpdate}
                  onDelete={handleTaskDelete}
                />
              ))}
            </div>
          )}
        </section>
      </div>
    </main>
  );
};

export default AuthenticatedPage;
