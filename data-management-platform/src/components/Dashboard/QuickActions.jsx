import React from 'react';
import { useNavigate } from 'react-router-dom';
import '../../styles/components.css';

const QuickActions = () => {
    const navigate = useNavigate();
    
    const actions = [
        { icon: '📊', label: 'New Report', color: '#3498db', action: () => {} },
        { icon: '📁', label: 'Upload File', color: '#2ecc71', action: () => navigate('/excel-processor') },
        { icon: '🔍', label: 'Analyze Data', color: '#e74c3c', action: () => {} },
        { icon: '📤', label: 'Export Data', color: '#f39c12', action: () => {} },
    ];

    return (
        <div className="quick-actions">
            <h3>Quick Actions</h3>
            <div className="actions-grid">
                {actions.map((action, index) => (
                    <button
                        key={index}
                        className="action-button"
                        style={{ borderLeftColor: action.color }}
                        onClick={action.action}
                    >
                        <span className="action-icon">{action.icon}</span>
                        <span className="action-label">{action.label}</span>
                    </button>
                ))}
            </div>
        </div>
    );
};

export default QuickActions;