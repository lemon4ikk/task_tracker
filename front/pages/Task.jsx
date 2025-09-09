import React, { useState } from 'react';
import styles from './styles.module.css';
import TaskModal from './TaskModal';

const Task = ({ task, onUpdate, onDelete }) => {
  const [showModal, setShowModal] = useState(false);

  const handleTaskClick = () => {
    if (!task?.id) {
      console.error("Cannot open modal: task ID is missing!");
      return;
    }
    setShowModal(true);
  };

  const handleCloseModal = () => {
    setShowModal(false);
  };

  return (
    <div>
      <div className={styles.task} onClick={handleTaskClick}>
        <h3 className={styles.taskTitle}>{task?.title || "Без названия"}</h3>
        <p>{task?.text || ""}</p>
      </div>

      {showModal && (
        <TaskModal
          task={task}
          onUpdate={onUpdate}
          onDelete={onDelete}
          onClose={handleCloseModal}
        />
      )}
    </div>
  );
};

export default Task;
