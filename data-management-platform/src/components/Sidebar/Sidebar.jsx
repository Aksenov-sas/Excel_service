import React from 'react';
import { Link, useLocation } from 'react-router-dom';
import '../../styles/components.css'; // Исправленный путь

const Sidebar = () => {
    const location = useLocation();

    const menuItems = [
        { path: '/', label: 'Dashboard', icon: '📊' },
        { path: '/overview', label: 'Overview', icon: '👁️' },
        { path: '/excel-processor', label: 'Excel Processor', icon: '📄' },
        { path: '/files', label: 'Files', icon: '📁' },
        { path: '/data-management', label: 'Data Management', icon: '🗃️' },
        { path: '/material-tests', label: 'Material Tests', icon: '🧪' },
        { path: '/table-editor', label: 'Table Editor', icon: '✏️' },
    ];

    return (
        <div className="sidebar">
            <h1 className="sidebar-title">Data Management Platform</h1>
            <nav className="sidebar-nav">
                {menuItems.map((item) => (
                    <Link
                        key={item.path}
                        to={item.path}
                        className={`nav-item ${location.pathname === item.path ? 'active' : ''}`}
                    >
                        <span className="nav-icon">{item.icon}</span>
                        <span className="nav-label">{item.label}</span>
                    </Link>
                ))}
            </nav>
        </div>
    );
};

export default Sidebar;