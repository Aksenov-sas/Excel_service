import React from 'react';
import '../../styles/components.css';

const Checkbox = ({ checked, onChange, label, id }) => {
    return (
        <div className="checkbox-container">
            <input
                type="checkbox"
                id={id}
                checked={checked}
                onChange={onChange}
                className="checkbox-input"
            />
            <label htmlFor={id} className="checkbox-label">
                {label}
            </label>
        </div>
    );
};

export default Checkbox;