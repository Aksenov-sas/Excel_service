import React, { useState, useEffect } from 'react';
import ApiClient from '../../utils/api';
import '../../styles/components.css';

const RecentActivity = () => {
    const [activities, setActivities] = useState([]);

    useEffect(() => {
        loadRecentActivity();
    }, []);

    const loadRecentActivity = async () => {
        try {
            // For now, we'll use the file upload history as recent activity
            // In a real implementation, we would have a dedicated endpoint for this            
            const tables = await ApiClient.getTables();
            
            const activitiesData = tables.slice(0, 5).map(table => ({
                action: 'File uploaded and processed',
                user: 'System',
                time: table.created_at ? new Date(table.created_at).toLocaleTimeString([], {hour: '2-digit', minute:'2-digit'}) : 'recently',
                fileName: table.original_name || table.filename
            }));
            
            setActivities(activitiesData);
        } catch (error) {
            console.error('Failed to load recent activity:', error);
            setActivities([]); // Show empty instead of mock data
        }
    };

    return (
        <div className="recent-activity">
            <h2>Recent Activity</h2>
            <div className="activity-list">
                {activities.length > 0 ? (
                    activities.map((activity, index) => (
                        <div key={index} className="activity-item">
                            <strong className="activity-action">{activity.action}</strong>
                            <div className="activity-details">
                                {activity.user} - {activity.time}
                                {activity.fileName && <div className="activity-filename">{activity.fileName}</div>}
                            </div>
                        </div>
                    ))
                ) : (
                    <div className="no-activity">No recent activity</div>
                )}
            </div>
        </div>
    );
};

export default RecentActivity;