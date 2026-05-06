// Modal Overlay - Fixed with proper background
import React from 'react';
import PropTypes from 'prop-types';
import styles from '../../CreatePostModal/CreatePostModal.module.css';

export function ModalOverlay({ children, onClick }) {
    return (
        <div 
            className={styles.modalOverlay}
            onClick={onClick}
        >
            <div onClick={(e) => e.stopPropagation()}>
                {children}
            </div>
        </div>
    );
}

ModalOverlay.propTypes = {
    children: PropTypes.node.isRequired,
    onClick: PropTypes.func
};