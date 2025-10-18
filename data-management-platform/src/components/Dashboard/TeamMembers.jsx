import React, { useState, useEffect } from 'react';
import '../../styles/components.css';

const TeamMembers = () => {
    const [members, setMembers] = useState([]);

    useEffect(() => {
        // In a real implementation, this would fetch from an API
        // For now showing an empty state
        setMembers([]);
    }, []);

    return (
        <div className="team-members">
            <h3>Team Members</h3>
            <div className="members-list">
                {members.length > 0 ? (
                    members.map((member, index) => (
                        <div key={index} className="member-item">
                            <div className="member-avatar">{member.avatar}</div>
                            <div className="member-info">
                                <div className="member-name">{member.name}</div>
                                <div className="member-role">{member.role}</div>
                            </div>
                            <div className={`member-status ${member.status}`}>
                                {member.status}
                            </div>
                        </div>
                    ))
                ) : (
                    <div className="no-members">No team members to display</div>
                )}
            </div>
        </div>
    );
};

export default TeamMembers;