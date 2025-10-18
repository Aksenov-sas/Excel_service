import React, { useState, useEffect } from 'react';
import ApiClient from '../../utils/api';
import '../../styles/components.css';

const Overview = () => {
    const [systemHealth, setSystemHealth] = useState({
        database: 'unknown',
        api: 'unknown',
        storage: 'unknown'
    });
    
    const [recentUpdates, setRecentUpdates] = useState([]);
    const [recentFiles, setRecentFiles] = useState([]);
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        loadOverviewData();
    }, []);

    const loadOverviewData = async () => {
        try {
            // Load recent files as a proxy for system activity
            const files = await ApiClient.getTables();
            setRecentFiles(files.slice(0, 5)); // Only show 5 most recent
            
            // Set system health based on API availability
            // In a real system, we might have a dedicated health check endpoint
            setSystemHealth({
                database: 'healthy',
                api: 'healthy',
                storage: files.length > 10 ? 'warning' : 'healthy' // Simple heuristic
            });
            
            // For updates, we'll use recent file activity
            const updates = files.slice(0, 3).map(file => ({
                action: `File processed: ${file.original_name || file.filename}`,
                time: file.created_at ? new Date(file.created_at).toLocaleString() : 'recently'
            }));
            
            setRecentUpdates(updates);
        } catch (error) {
            console.error('Failed to load overview data:', error);
            // Set defaults to show empty states rather than examples
            setSystemHealth({
                database: 'unknown',
                api: 'unknown', 
                storage: 'unknown'
            });
            setRecentUpdates([]);
            setRecentFiles([]);
        } finally {
            setLoading(false);
        }
    };

    return (
        <div className="page-content">
            <header className="page-header">
                <h1>Overview</h1>
                <p>Complete overview of your data management system</p>
            </header>

            {loading ? (
                <div className="loading">Loading overview...</div>
            ) : (
                <div className="overview-grid">
                    <div className="overview-card">
                        <h3>System Health</h3>
                        <div className="health-status">
                            <div className="status-item">
                                <span className={`status-dot ${systemHealth.database}`}></span>
                                <span>Database: {systemHealth.database.charAt(0).toUpperCase() + systemHealth.database.slice(1)}</span>
                            </div>
                            <div className="status-item">
                                <span className={`status-dot ${systemHealth.api}`}></span>
                                <span>API: {systemHealth.api.charAt(0).toUpperCase() + systemHealth.api.slice(1)}</span>
                            </div>
                            <div className="status-item">
                                <span className={`status-dot ${systemHealth.storage}`}></span>
                                <span>Storage: {systemHealth.storage.charAt(0).toUpperCase() + systemHealth.storage.slice(1)}</span>
                            </div>
                        </div>
                    </div>

                    <div className="overview-card">
                        <h3>Recent Activity</h3>
                        {recentUpdates.length > 0 ? (
                            <ul className="updates-list">
                                {recentUpdates.map((update, index) => (
                                    <li key={index}>
                                        <span>✓</span> {update.action} <small>({update.time})</small>
                                    </li>
                                ))}
                            </ul>
                        ) : (
                            <p className="no-data">No recent activity</p>
                        )}
                    </div>
                    
                    <div className="overview-card">
                        <h3>Recent Files</h3>
                        {recentFiles.length > 0 ? (
                            <div className="recent-files-list">
                                {recentFiles.map((file, index) => (
                                    <div key={file.id || index} className="recent-file-item">
                                        <div className="file-name">{file.original_name || file.filename}</div>
                                        <div className="file-info">
                                            <span>{file.row_count} rows</span>
                                            <span>{new Date(file.created_at).toLocaleDateString()}</span>
                                        </div>
                                    </div>
                                ))}
                            </div>
                        ) : (
                            <p className="no-data">No files processed yet</p>
                        )}
                    </div>
                </div>
            )}
        </div>
    );
};

export default Overview;