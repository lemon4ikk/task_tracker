import React, { useState, useEffect } from 'react';
import styles from './styles.module.css';

const TaskModal = ({ task, onUpdate, onDelete, onClose }) => {
  const [title, setTitle] = useState(task?.title || '');
  const [text, setText] = useState(task?.text || '');
  const [completed, setCompleted] = useState(task?.completed || false);

  // Общая функция обновления задачи
  const updateTask = (newValues = {}) => {
    if (!task?.id) return;
    onUpdate({
      id: task.id,
      title,
      text,
      completed,
      status: completed ? "completed" : "pending",
      ...newValues,
    });
  };

  const handleTitleChange = (event) => {
    const newTitle = event.target.value;
    setTitle(newTitle);
    updateTask({ title: newTitle });
  };

  const handleTextChange = (event) => {
    const newText = event.target.value;
    setText(newText);
    updateTask({ text: newText });
  };

  const handleCheckboxChange = () => {
    const newCompleted = !completed;
    setCompleted(newCompleted);
    updateTask({ completed: newCompleted, status: newCompleted ? "completed" : "pending" });
  };

  const handleDelete = () => {
    if (!task?.id) return;
    onDelete(task.id);
    onClose();
  };

  return (
    <div className={styles.modal}>
      <div className={styles.modalContent}>
        <label>Title:</label>
        <input type="text" value={title} onChange={handleTitleChange} />
        
        <label>Description:</label>
        <textarea value={text} onChange={handleTextChange} />
        
        <label>
          <input type="checkbox" checked={completed} onChange={handleCheckboxChange} />
          Completed
        </label>
        
        <div style={{ marginTop: "15px" }}>
          <button onClick={handleDelete}>Delete</button>
          <button className={styles.closeButton} onClick={onClose}>Close</button>
        </div>
      </div>
    </div>
  );
};

export default TaskModal;
