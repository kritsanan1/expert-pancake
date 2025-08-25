This file is a merged representation of the entire codebase, combined into a single document by Repomix.
The content has been processed where security check has been disabled.

# File Summary

## Purpose
This file contains a packed representation of the entire repository's contents.
It is designed to be easily consumable by AI systems for analysis, code review,
or other automated processes.

## File Format
The content is organized as follows:
1. This summary section
2. Repository information
3. Directory structure
4. Repository files (if enabled)
5. Multiple file entries, each consisting of:
  a. A header with the file path (## File: path/to/file)
  b. The full contents of the file in a code block

## Usage Guidelines
- This file should be treated as read-only. Any changes should be made to the
  original repository files, not this packed version.
- When processing this file, use the file path to distinguish
  between different files in the repository.
- Be aware that this file may contain sensitive information. Handle it with
  the same level of security as you would the original repository.

## Notes
- Some files may have been excluded based on .gitignore rules and Repomix's configuration
- Binary files are not included in this packed representation. Please refer to the Repository Structure section for a complete list of file paths, including binary files
- Files matching patterns in .gitignore are excluded
- Files matching default ignore patterns are excluded
- Security check has been disabled - content may contain sensitive information
- Files are sorted by Git change count (files with more changes are at the bottom)

# Directory Structure
```
project/
  .bolt/
    config.json
    prompt
  src/
    components/
      analytics/
        ChannelAnalytics.tsx
        ContentPerformance.tsx
        MetricsOverview.tsx
        PlanningInsights.tsx
      calendar/
        CalendarGrid.tsx
        ContentCard.tsx
      collaboration/
        ActivityFeed.tsx
        RecentCollaboration.tsx
        SharedProjects.tsx
        TeamMembers.tsx
      dashboard/
        ContentPillars.tsx
        QuickActions.tsx
        RecentActivity.tsx
        UpcomingDeadlines.tsx
      ideation/
        IdeaBoard.tsx
        IdeaCapture.tsx
        TopicClusters.tsx
      library/
        AssetGrid.tsx
        AssetList.tsx
        FolderTree.tsx
      strategy/
        ContentBriefs.tsx
        ContentPillarsStrategy.tsx
        StrategicGoals.tsx
      Navigation.tsx
    pages/
      Analytics.tsx
      Calendar.tsx
      Collaboration.tsx
      Dashboard.tsx
      Ideation.tsx
      Library.tsx
      Strategy.tsx
    App.tsx
    index.css
    main.tsx
    vite-env.d.ts
  .gitignore
  eslint.config.js
  index.html
  package.json
  postcss.config.js
  tailwind.config.js
  tsconfig.app.json
  tsconfig.json
  tsconfig.node.json
  vite.config.ts
```

# Files

## File: project/.bolt/config.json
```json
{
  "template": "bolt-vite-react-ts"
}
```

## File: project/.bolt/prompt
```
For all designs I ask you to make, have them be beautiful, not cookie cutter. Make webpages that are fully featured and worthy for production.

By default, this template supports JSX syntax with Tailwind CSS classes, React hooks, and Lucide React for icons. Do not install other packages for UI themes, icons, etc unless absolutely necessary or I request them.

Use icons from lucide-react for logos.
```

## File: project/src/components/analytics/ChannelAnalytics.tsx
```typescript
import React from 'react';
import { TrendingUp, TrendingDown } from 'lucide-react';

const ChannelAnalytics = () => {
  const channels = [
    {
      name: 'LinkedIn',
      views: '18.2K',
      engagement: '6.8%',
      change: '+15.2%',
      trend: 'up',
      color: 'bg-warm-blue',
    },
    {
      name: 'Blog',
      views: '12.4K',
      engagement: '4.2%',
      change: '+8.7%',
      trend: 'up',
      color: 'bg-sage',
    },
    {
      name: 'Twitter',
      views: '9.1K',
      engagement: '3.8%',
      change: '-2.1%',
      trend: 'down',
      color: 'bg-warm-blue/80',
    },
    {
      name: 'Newsletter',
      views: '5.6K',
      engagement: '12.4%',
      change: '+22.3%',
      trend: 'up',
      color: 'bg-dusty-purple',
    },
    {
      name: 'YouTube',
      views: '3.2K',
      engagement: '8.9%',
      change: '+45.6%',
      trend: 'up',
      color: 'bg-muted-rose',
    },
  ];

  return (
    <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100">
      <div className="flex items-center justify-between mb-6">
        <h2 className="text-lg font-semibold text-neutral-900">Channel Performance</h2>
        <button className="text-sage hover:text-sage/80 text-sm font-medium transition-colors duration-200">
          Detailed Report
        </button>
      </div>

      <div className="space-y-4">
        {channels.map((channel, index) => (
          <div
            key={index}
            className="flex items-center justify-between p-4 border border-neutral-200 rounded-xl hover:border-neutral-300 transition-all duration-200"
          >
            <div className="flex items-center space-x-4">
              <div className={`w-10 h-10 ${channel.color} rounded-xl flex items-center justify-center`}>
                <span className="text-white font-medium text-sm">
                  {channel.name.substring(0, 2)}
                </span>
              </div>
              <div>
                <h3 className="font-medium text-neutral-900">{channel.name}</h3>
                <div className="flex items-center space-x-4 text-sm text-neutral-500">
                  <span>{channel.views} views</span>
                  <span>{channel.engagement} engagement</span>
                </div>
              </div>
            </div>

            <div className={`flex items-center space-x-1 text-sm font-medium ${
              channel.trend === 'up' ? 'text-emerald-600' : 'text-red-500'
            }`}>
              {channel.trend === 'up' ? (
                <TrendingUp className="w-4 h-4" />
              ) : (
                <TrendingDown className="w-4 h-4" />
              )}
              <span>{channel.change}</span>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default ChannelAnalytics;
```

## File: project/src/components/analytics/ContentPerformance.tsx
```typescript
import React from 'react';
import { TrendingUp, Eye, Heart, MessageCircle, MoreHorizontal } from 'lucide-react';

const ContentPerformance = () => {
  const topContent = [
    {
      title: 'The Future of AI in Marketing',
      type: 'Blog Post',
      views: '12.4K',
      engagement: '8.2%',
      likes: '1.2K',
      comments: '234',
      pillar: 'Thought Leadership',
      publishDate: '2024-01-10',
      trend: 'up',
    },
    {
      title: 'Product Update: New Dashboard Features',
      type: 'LinkedIn Article',
      views: '8.7K',
      engagement: '6.8%',
      likes: '890',
      comments: '156',
      pillar: 'Product Education',
      publishDate: '2024-01-12',
      trend: 'up',
    },
    {
      title: 'Customer Success: How TechCorp Scaled',
      type: 'Case Study',
      views: '6.3K',
      engagement: '5.4%',
      likes: '672',
      comments: '89',
      pillar: 'Community Building',
      publishDate: '2024-01-08',
      trend: 'down',
    },
    {
      title: '2024 Industry Report: Market Trends',
      type: 'Research Report',
      views: '15.2K',
      engagement: '9.1%',
      likes: '1.8K',
      comments: '298',
      pillar: 'Industry Insights',
      publishDate: '2024-01-05',
      trend: 'up',
    },
  ];

  return (
    <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100">
      <div className="flex items-center justify-between mb-6">
        <h2 className="text-lg font-semibold text-neutral-900">Top Performing Content</h2>
        <button className="text-sage hover:text-sage/80 text-sm font-medium transition-colors duration-200">
          View All
        </button>
      </div>

      <div className="space-y-4">
        {topContent.map((content, index) => (
          <div
            key={index}
            className="p-4 border border-neutral-200 rounded-xl hover:border-neutral-300 transition-all duration-200 hover:shadow-soft"
          >
            <div className="flex items-start justify-between mb-3">
              <div className="flex-1">
                <div className="flex items-center space-x-2 mb-1">
                  <h3 className="font-medium text-neutral-900">{content.title}</h3>
                  <div className={`flex items-center space-x-1 ${
                    content.trend === 'up' ? 'text-emerald-500' : 'text-red-500'
                  }`}>
                    <TrendingUp className={`w-3 h-3 ${content.trend === 'down' ? 'rotate-180' : ''}`} />
                  </div>
                </div>
                <div className="flex items-center space-x-3 text-sm text-neutral-500">
                  <span>{content.type}</span>
                  <span>•</span>
                  <span>{content.publishDate}</span>
                  <span>•</span>
                  <span className="text-sage font-medium">{content.pillar}</span>
                </div>
              </div>
              <button className="p-1 hover:bg-neutral-100 rounded-lg transition-colors duration-200">
                <MoreHorizontal className="w-4 h-4 text-neutral-500" />
              </button>
            </div>

            <div className="grid grid-cols-4 gap-4">
              <div className="text-center">
                <div className="flex items-center justify-center space-x-1 text-neutral-500 mb-1">
                  <Eye className="w-3 h-3" />
                  <span className="text-xs">Views</span>
                </div>
                <div className="font-semibold text-neutral-900">{content.views}</div>
              </div>
              
              <div className="text-center">
                <div className="flex items-center justify-center space-x-1 text-neutral-500 mb-1">
                  <TrendingUp className="w-3 h-3" />
                  <span className="text-xs">Engagement</span>
                </div>
                <div className="font-semibold text-neutral-900">{content.engagement}</div>
              </div>
              
              <div className="text-center">
                <div className="flex items-center justify-center space-x-1 text-neutral-500 mb-1">
                  <Heart className="w-3 h-3" />
                  <span className="text-xs">Likes</span>
                </div>
                <div className="font-semibold text-neutral-900">{content.likes}</div>
              </div>
              
              <div className="text-center">
                <div className="flex items-center justify-center space-x-1 text-neutral-500 mb-1">
                  <MessageCircle className="w-3 h-3" />
                  <span className="text-xs">Comments</span>
                </div>
                <div className="font-semibold text-neutral-900">{content.comments}</div>
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default ContentPerformance;
```

## File: project/src/components/analytics/MetricsOverview.tsx
```typescript
import React from 'react';
import { TrendingUp, TrendingDown, Eye, Heart, MessageCircle, Share } from 'lucide-react';

interface MetricsOverviewProps {
  timeRange: string;
}

const MetricsOverview: React.FC<MetricsOverviewProps> = ({ timeRange }) => {
  const metrics = [
    {
      label: 'Total Views',
      value: '24.8K',
      change: '+12.5%',
      trend: 'up',
      icon: Eye,
      color: 'text-warm-blue',
    },
    {
      label: 'Engagement Rate',
      value: '4.2%',
      change: '+0.8%',
      trend: 'up',
      icon: Heart,
      color: 'text-muted-rose',
    },
    {
      label: 'Comments',
      value: '1.2K',
      change: '-2.1%',
      trend: 'down',
      icon: MessageCircle,
      color: 'text-soft-emerald',
    },
    {
      label: 'Shares',
      value: '892',
      change: '+18.3%',
      trend: 'up',
      icon: Share,
      color: 'text-dusty-purple',
    },
  ];

  return (
    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
      {metrics.map((metric, index) => (
        <div
          key={index}
          className="bg-white rounded-xl p-6 shadow-soft border border-neutral-100 hover:shadow-medium transition-shadow duration-250"
        >
          <div className="flex items-center justify-between mb-4">
            <div className={`w-10 h-10 bg-neutral-100 rounded-xl flex items-center justify-center`}>
              <metric.icon className={`w-5 h-5 ${metric.color}`} />
            </div>
            <div className={`flex items-center space-x-1 text-sm font-medium ${
              metric.trend === 'up' ? 'text-emerald-600' : 'text-red-500'
            }`}>
              {metric.trend === 'up' ? (
                <TrendingUp className="w-4 h-4" />
              ) : (
                <TrendingDown className="w-4 h-4" />
              )}
              <span>{metric.change}</span>
            </div>
          </div>
          
          <div className="text-2xl font-bold text-neutral-900 mb-1">{metric.value}</div>
          <div className="text-sm text-neutral-600">{metric.label}</div>
        </div>
      ))}
    </div>
  );
};

export default MetricsOverview;
```

## File: project/src/components/analytics/PlanningInsights.tsx
```typescript
import React from 'react';
import { Lightbulb, TrendingUp, Target, Calendar } from 'lucide-react';

const PlanningInsights = () => {
  const insights = [
    {
      type: 'recommendation',
      icon: Lightbulb,
      title: 'Optimize Posting Time',
      description: 'Your LinkedIn posts perform 23% better when published at 2 PM EST.',
      action: 'Schedule content',
      color: 'text-warm-amber',
      bgColor: 'bg-warm-amber/10',
    },
    {
      type: 'trend',
      icon: TrendingUp,
      title: 'AI Content Trending',
      description: 'AI-related content has 45% higher engagement. Consider more AI topics.',
      action: 'Create AI content',
      color: 'text-soft-emerald',
      bgColor: 'bg-soft-emerald/10',
    },
    {
      type: 'goal',
      icon: Target,
      title: 'Goal Progress',
      description: 'You\'re 89% towards your monthly content goal. 3 more pieces needed.',
      action: 'Plan content',
      color: 'text-sage',
      bgColor: 'bg-sage/5',
    },
    {
      type: 'planning',
      icon: Calendar,
      title: 'Content Gap',
      description: 'No content scheduled for next Tuesday. Consider filling this slot.',
      action: 'Schedule content',
      color: 'text-warm-blue',
      bgColor: 'bg-warm-blue/10',
    },
  ];

  const bestPerformingTopics = [
    { topic: 'AI & Machine Learning', score: 94 },
    { topic: 'Remote Work', score: 87 },
    { topic: 'Product Updates', score: 82 },
    { topic: 'Customer Stories', score: 78 },
    { topic: 'Industry Trends', score: 73 },
  ];

  return (
    <div className="space-y-6">
      {/* Planning Insights */}
      <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100">
        <h2 className="text-lg font-semibold text-neutral-900 mb-6">Planning Insights</h2>
        
        <div className="space-y-4">
          {insights.map((insight, index) => (
            <div
              key={index}
              className={`p-4 rounded-xl border ${insight.bgColor} border-${insight.color.replace('text-', '')}/20`}
            >
              <div className="flex items-start space-x-3">
                <div className={`w-8 h-8 ${insight.bgColor} rounded-lg flex items-center justify-center flex-shrink-0`}>
                  <insight.icon className={`w-4 h-4 ${insight.color}`} />
                </div>
                <div className="flex-1 min-w-0">
                  <h3 className="font-medium text-neutral-900 mb-1">{insight.title}</h3>
                  <p className="text-sm text-neutral-600 mb-3">{insight.description}</p>
                  <button className={`text-sm font-medium ${insight.color} hover:opacity-80 transition-opacity duration-200`}>
                    {insight.action} →
                  </button>
                </div>
              </div>
            </div>
          ))}
        </div>
      </div>

      {/* Best Performing Topics */}
      <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100">
        <h2 className="text-lg font-semibold text-neutral-900 mb-6">Best Performing Topics</h2>
        
        <div className="space-y-3">
          {bestPerformingTopics.map((topic, index) => (
            <div key={index} className="flex items-center justify-between">
              <span className="text-sm font-medium text-neutral-900">{topic.topic}</span>
              <div className="flex items-center space-x-2">
                <div className="w-16 bg-neutral-100 rounded-full h-2">
                  <div
                    className="h-2 bg-sage rounded-full transition-all duration-500 ease-out"
                    style={{ width: `${topic.score}%` }}
                  />
                </div>
                <span className="text-sm text-neutral-500 font-medium">{topic.score}</span>
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
};

export default PlanningInsights;
```

## File: project/src/components/calendar/CalendarGrid.tsx
```typescript
import React, { useState } from 'react';
import { useDrop } from 'react-dnd';
import { format, addDays, startOfWeek, endOfWeek, eachDayOfInterval } from 'date-fns';

interface CalendarGridProps {
  view: 'month' | 'week' | 'day';
  currentDate: Date;
  onDateClick?: (date: Date) => void;
}

const CalendarGrid: React.FC<CalendarGridProps> = ({ view, currentDate, onDateClick }) => {
  const [draggedContent, setDraggedContent] = useState<any>(null);

  const getDaysInMonth = (date: Date) => {
    const year = date.getFullYear();
    const month = date.getMonth();
    const firstDay = new Date(year, month, 1);
    const lastDay = new Date(year, month + 1, 0);
    const startDate = new Date(firstDay);
    startDate.setDate(startDate.getDate() - firstDay.getDay());
    
    const days = [];
    for (let i = 0; i < 42; i++) {
      const day = new Date(startDate);
      day.setDate(startDate.getDate() + i);
      days.push(day);
    }
    return days;
  };

  const getWeekDays = (date: Date) => {
    const start = startOfWeek(date);
    const end = endOfWeek(date);
    return eachDayOfInterval({ start, end });
  };

  const days = getDaysInMonth(currentDate);
  const weekDays = getWeekDays(currentDate);
  const weekdays = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];

  if (view === 'month') {
    return (
      <div className="p-3 sm:p-6">
        {/* Weekday Headers */}
        <div className="grid grid-cols-7 mb-4">
          {weekdays.map((day) => (
            <div key={day} className="p-2 sm:p-3 text-center text-xs sm:text-sm font-medium text-neutral-500">
              {day}
            </div>
          ))}
        </div>

        {/* Calendar Days */}
        <div className="grid grid-cols-7 gap-1 sm:gap-2">
          {days.map((day, index) => {
            const isCurrentMonth = day.getMonth() === currentDate.getMonth();
            const isToday = day.toDateString() === new Date().toDateString();

            return (
              <CalendarDay
                key={index}
                date={day}
                isCurrentMonth={isCurrentMonth}
                isToday={isToday}
                onDateClick={onDateClick}
                onContentDrop={(content) => {
                  console.log('Content dropped on', format(day, 'yyyy-MM-dd'), content);
                }}
              />
            );
          })}
        </div>
      </div>
    );
  }

  if (view === 'week') {
    return (
      <div className="p-3 sm:p-6 overflow-x-auto">
        <div className="grid grid-cols-8 gap-1">
          <div className="p-3"></div>
          {weekDays.map((day) => (
            <div key={day.toISOString()} className="p-3 text-center">
              <div className="text-sm font-medium text-neutral-900">
                {format(day, 'EEE')}
              </div>
              <div className={`text-lg font-semibold mt-1 ${
                day.toDateString() === new Date().toDateString() 
                  ? 'text-sage' 
                  : 'text-neutral-700'
              }`}>
                {format(day, 'd')}
              </div>
            </div>
          ))}
          
          {Array.from({ length: 24 }, (_, hour) => (
            <React.Fragment key={hour}>
              <div className="p-2 text-xs text-neutral-500 text-right border-r border-neutral-100">
                {format(new Date().setHours(hour, 0, 0, 0), 'ha')}
              </div>
              {weekDays.map((day) => (
                <div
                  key={`${day.toISOString()}-${hour}`}
                  className="min-h-[60px] border border-neutral-100 hover:bg-neutral-50 transition-colors duration-200"
                />
              ))}
            </React.Fragment>
          ))}
        </div>
      </div>
    );
  }

  if (view === 'day') {
    return (
      <div className="p-3 sm:p-6">
        <div className="text-center mb-6">
          <h3 className="text-xl sm:text-2xl font-bold text-neutral-900">
            {format(currentDate, 'EEEE, MMMM d, yyyy')}
          </h3>
        </div>
        
        <div className="grid grid-cols-2 gap-1">
          <div className="space-y-1">
            {Array.from({ length: 24 }, (_, hour) => (
              <div key={hour} className="flex items-center">
                <div className="w-12 sm:w-16 text-xs text-neutral-500 text-right pr-2 sm:pr-4">
                  {format(new Date().setHours(hour, 0, 0, 0), 'ha')}
                </div>
                <div className="flex-1 min-h-[40px] sm:min-h-[60px] border border-neutral-100 hover:bg-neutral-50 transition-colors duration-200 rounded-lg" />
              </div>
            ))}
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="p-3 sm:p-6">
      <div className="text-center text-neutral-500">
        View not implemented
      </div>
    </div>
  );
};

interface CalendarDayProps {
  date: Date;
  isCurrentMonth: boolean;
  isToday: boolean;
  onDateClick?: (date: Date) => void;
  onContentDrop?: (content: any) => void;
}

const CalendarDay: React.FC<CalendarDayProps> = ({ date, isCurrentMonth, isToday, onDateClick, onContentDrop }) => {
  const [{ isOver }, drop] = useDrop({
    accept: 'content',
    drop: (item) => {
      if (onContentDrop) {
        onContentDrop(item);
      }
    },
    collect: (monitor) => ({
      isOver: monitor.isOver(),
    }),
  });

  const sampleContent = date.getDate() % 7 === 0 && isCurrentMonth ? {
    title: 'Blog Post',
    type: 'blog',
    time: '2:00 PM',
  } : null;

  return (
    <div
      ref={drop}
      onClick={() => onDateClick && onDateClick(date)}
      className={`min-h-[80px] sm:min-h-[120px] p-2 sm:p-3 border border-neutral-100 transition-all duration-200 ${
        isCurrentMonth ? 'bg-white' : 'bg-neutral-50'
      } ${
        isOver ? 'bg-sage/5 border-sage/30' : ''
      } hover:bg-neutral-50 cursor-pointer ${
        onDateClick ? 'hover:border-sage/30' : ''
      }`}
    >
      <div className={`text-sm font-medium mb-2 ${
        isToday 
          ? 'w-5 h-5 sm:w-6 sm:h-6 bg-sage text-white rounded-full flex items-center justify-center text-xs'
          : isCurrentMonth 
            ? 'text-neutral-900' 
            : 'text-neutral-400'
      }`}>
        {date.getDate()}
      </div>

      {sampleContent && (
        <div className="bg-sage/10 text-sage p-1 sm:p-2 rounded-lg text-xs mb-2 border border-sage/20 cursor-pointer hover:bg-sage/20 transition-colors duration-200">
          <div className="font-medium">{sampleContent.title}</div>
          <div className="text-sage/70 hidden sm:block">{sampleContent.time}</div>
        </div>
      )}
    </div>
  );
};

export default CalendarGrid;
```

## File: project/src/components/calendar/ContentCard.tsx
```typescript
import React from 'react';
import { useDrag } from 'react-dnd';
import { FileText, Instagram, Mail, Clock } from 'lucide-react';

interface ContentCardProps {
  title: string;
  type: 'blog' | 'social' | 'email';
  status: 'draft' | 'scheduled' | 'review';
  dueDate: string;
  pillar: string;
}

const ContentCard: React.FC<ContentCardProps> = ({ title, type, status, dueDate, pillar }) => {
  const [{ isDragging }, drag] = useDrag({
    type: 'content',
    item: { title, type, status },
    collect: (monitor) => ({
      isDragging: monitor.isDragging(),
    }),
  });

  const getTypeIcon = () => {
    switch (type) {
      case 'blog':
        return <FileText className="w-4 h-4" />;
      case 'social':
        return <Instagram className="w-4 h-4" />;
      case 'email':
        return <Mail className="w-4 h-4" />;
      default:
        return <FileText className="w-4 h-4" />;
    }
  };

  const getStatusColor = () => {
    switch (status) {
      case 'draft':
        return 'bg-amber-100 text-amber-700 border-amber-200';
      case 'scheduled':
        return 'bg-sage/10 text-sage border-sage/20';
      case 'review':
        return 'bg-blue-100 text-blue-700 border-blue-200';
      default:
        return 'bg-neutral-100 text-neutral-700 border-neutral-200';
    }
  };

  return (
    <div
      ref={drag}
      className={`bg-white rounded-xl p-4 shadow-soft border border-neutral-100 cursor-move transition-all duration-250 hover:shadow-medium ${
        isDragging ? 'opacity-50 scale-95' : ''
      }`}
    >
      <div className="flex items-center justify-between mb-3">
        <div className="flex items-center space-x-2">
          <div className="w-8 h-8 bg-neutral-100 rounded-lg flex items-center justify-center">
            {getTypeIcon()}
          </div>
          <span className={`px-2 py-1 rounded-lg text-xs font-medium border ${getStatusColor()}`}>
            {status}
          </span>
        </div>
      </div>

      <h3 className="font-medium text-neutral-900 mb-2">{title}</h3>
      <p className="text-sm text-neutral-600 mb-3">{pillar}</p>
      
      <div className="flex items-center text-xs text-neutral-500">
        <Clock className="w-3 h-3 mr-1" />
        Due {dueDate}
      </div>
    </div>
  );
};

export default ContentCard;
```

## File: project/src/components/collaboration/ActivityFeed.tsx
```typescript
import React from 'react';
import { Activity, TrendingUp, MessageCircle, Users } from 'lucide-react';

const ActivityFeed = () => {
  const feedItems = [
    {
      type: 'milestone',
      icon: TrendingUp,
      message: 'Team reached 90% of monthly content goal',
      time: '1 hour ago',
      color: 'text-soft-emerald',
    },
    {
      type: 'discussion',
      icon: MessageCircle,
      message: 'New discussion started in Q1 Campaign',
      time: '3 hours ago',
      color: 'text-warm-blue',
    },
    {
      type: 'team',
      icon: Users,
      message: 'Emma joined the Social Media project',
      time: '5 hours ago',
      color: 'text-dusty-purple',
    },
    {
      type: 'activity',
      icon: Activity,
      message: 'Content calendar updated with 5 new items',
      time: '8 hours ago',
      color: 'text-sage',
    },
    {
      type: 'milestone',
      icon: TrendingUp,
      message: 'Thought Leadership content hit 10K views',
      time: '1 day ago',
      color: 'text-soft-emerald',
    },
  ];

  return (
    <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100">
      <h2 className="text-lg font-semibold text-neutral-900 mb-6">Activity Feed</h2>
      
      <div className="space-y-4">
        {feedItems.map((item, index) => (
          <div key={index} className="flex items-start space-x-3">
            <div className={`w-8 h-8 bg-neutral-100 rounded-lg flex items-center justify-center flex-shrink-0`}>
              <item.icon className={`w-4 h-4 ${item.color}`} />
            </div>
            <div className="flex-1 min-w-0">
              <p className="text-sm text-neutral-900 mb-1">{item.message}</p>
              <p className="text-xs text-neutral-500">{item.time}</p>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default ActivityFeed;
```

## File: project/src/components/collaboration/RecentCollaboration.tsx
```typescript
import React from 'react';
import { MessageCircle, FileText, Eye, Edit, Clock } from 'lucide-react';

const RecentCollaboration = () => {
  const activities = [
    {
      type: 'comment',
      user: 'Mike Johnson',
      action: 'commented on',
      target: '"AI in Marketing" blog post',
      content: 'Great insights on the automation section. Should we add more examples?',
      time: '2 hours ago',
      avatar: 'https://images.pexels.com/photos/91227/pexels-photo-91227.jpeg?auto=compress&cs=tinysrgb&w=100',
    },
    {
      type: 'edit',
      user: 'Emma Davis',
      action: 'updated visuals for',
      target: 'Product Launch Campaign',
      content: 'Added new hero images and updated brand colors across all materials.',
      time: '4 hours ago',
      avatar: 'https://images.pexels.com/photos/1239291/pexels-photo-1239291.jpeg?auto=compress&cs=tinysrgb&w=100',
    },
    {
      type: 'review',
      user: 'John Wilson',
      action: 'requested review for',
      target: 'Customer Success Video',
      content: 'Video editing complete. Ready for final approval before publishing.',
      time: '6 hours ago',
      avatar: 'https://images.pexels.com/photos/220453/pexels-photo-220453.jpeg?auto=compress&cs=tinysrgb&w=100',
    },
    {
      type: 'create',
      user: 'Lisa Park',
      action: 'created new content brief',
      target: 'Social Media Q2 Strategy',
      content: 'Outlined strategy for Instagram and LinkedIn growth initiatives.',
      time: '1 day ago',
      avatar: 'https://images.pexels.com/photos/415829/pexels-photo-415829.jpeg?auto=compress&cs=tinysrgb&w=100',
    },
  ];

  const getActivityIcon = (type: string) => {
    switch (type) {
      case 'comment':
        return <MessageCircle className="w-4 h-4 text-blue-500" />;
      case 'edit':
        return <Edit className="w-4 h-4 text-emerald-500" />;
      case 'review':
        return <Eye className="w-4 h-4 text-purple-500" />;
      case 'create':
        return <FileText className="w-4 h-4 text-sage" />;
      default:
        return <FileText className="w-4 h-4 text-neutral-500" />;
    }
  };

  return (
    <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100">
      <div className="flex items-center justify-between mb-6">
        <h2 className="text-lg font-semibold text-neutral-900">Recent Collaboration</h2>
        <button className="text-sage hover:text-sage/80 text-sm font-medium transition-colors duration-200">
          View All Activity
        </button>
      </div>

      <div className="space-y-4">
        {activities.map((activity, index) => (
          <div
            key={index}
            className="flex items-start space-x-3 p-4 rounded-xl hover:bg-neutral-50 transition-colors duration-200"
          >
            <img
              src={activity.avatar}
              alt={activity.user}
              className="w-8 h-8 rounded-xl object-cover flex-shrink-0"
            />
            
            <div className="flex-1 min-w-0">
              <div className="flex items-center space-x-2 mb-1">
                {getActivityIcon(activity.type)}
                <span className="text-sm text-neutral-900">
                  <span className="font-medium">{activity.user}</span> {activity.action}{' '}
                  <span className="font-medium">{activity.target}</span>
                </span>
              </div>
              
              <p className="text-sm text-neutral-600 mb-2">{activity.content}</p>
              
              <div className="flex items-center text-xs text-neutral-500">
                <Clock className="w-3 h-3 mr-1" />
                {activity.time}
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default RecentCollaboration;
```

## File: project/src/components/collaboration/SharedProjects.tsx
```typescript
import React from 'react';
import { Users, Calendar, MoreHorizontal, Clock } from 'lucide-react';

const SharedProjects = () => {
  const projects = [
    {
      title: 'Q1 Product Launch Campaign',
      description: 'Comprehensive content strategy for new feature rollout',
      members: [
        'https://images.pexels.com/photos/774909/pexels-photo-774909.jpeg?auto=compress&cs=tinysrgb&w=100',
        'https://images.pexels.com/photos/91227/pexels-photo-91227.jpeg?auto=compress&cs=tinysrgb&w=100',
        'https://images.pexels.com/photos/1239291/pexels-photo-1239291.jpeg?auto=compress&cs=tinysrgb&w=100',
      ],
      progress: 75,
      deadline: '2 weeks left',
      status: 'active',
    },
    {
      title: 'Thought Leadership Series',
      description: 'Industry insights and predictions for 2024',
      members: [
        'https://images.pexels.com/photos/774909/pexels-photo-774909.jpeg?auto=compress&cs=tinysrgb&w=100',
        'https://images.pexels.com/photos/220453/pexels-photo-220453.jpeg?auto=compress&cs=tinysrgb&w=100',
      ],
      progress: 90,
      deadline: '1 week left',
      status: 'review',
    },
    {
      title: 'Social Media Rebranding',
      description: 'Visual identity update across all social platforms',
      members: [
        'https://images.pexels.com/photos/1239291/pexels-photo-1239291.jpeg?auto=compress&cs=tinysrgb&w=100',
        'https://images.pexels.com/photos/415829/pexels-photo-415829.jpeg?auto=compress&cs=tinysrgb&w=100',
      ],
      progress: 45,
      deadline: '3 weeks left',
      status: 'planning',
    },
  ];

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'active':
        return 'bg-sage/10 text-sage border-sage/20';
      case 'review':
        return 'bg-amber-100 text-amber-700 border-amber-200';
      case 'planning':
        return 'bg-blue-100 text-blue-700 border-blue-200';
      default:
        return 'bg-neutral-100 text-neutral-700 border-neutral-200';
    }
  };

  return (
    <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100">
      <div className="flex items-center justify-between mb-6">
        <h2 className="text-lg font-semibold text-neutral-900">Shared Projects</h2>
        <button className="text-sage hover:text-sage/80 text-sm font-medium transition-colors duration-200">
          View All
        </button>
      </div>

      <div className="space-y-4">
        {projects.map((project, index) => (
          <div
            key={index}
            className="p-5 border border-neutral-200 rounded-xl hover:border-neutral-300 transition-all duration-200 hover:shadow-soft"
          >
            <div className="flex items-start justify-between mb-4">
              <div className="flex-1">
                <div className="flex items-center space-x-3 mb-2">
                  <h3 className="font-semibold text-neutral-900">{project.title}</h3>
                  <span className={`px-2 py-1 rounded-lg text-xs font-medium border ${getStatusColor(project.status)}`}>
                    {project.status}
                  </span>
                </div>
                <p className="text-neutral-600 text-sm">{project.description}</p>
              </div>
              <button className="p-1 hover:bg-neutral-100 rounded-lg transition-colors duration-200">
                <MoreHorizontal className="w-4 h-4 text-neutral-500" />
              </button>
            </div>

            <div className="flex items-center justify-between mb-4">
              <div className="flex items-center space-x-3">
                <div className="flex items-center space-x-1">
                  <Users className="w-4 h-4 text-neutral-500" />
                  <div className="flex -space-x-2">
                    {project.members.map((avatar, avatarIndex) => (
                      <img
                        key={avatarIndex}
                        src={avatar}
                        alt=""
                        className="w-6 h-6 rounded-full border-2 border-white object-cover"
                      />
                    ))}
                  </div>
                </div>
                
                <div className="flex items-center space-x-1 text-sm text-neutral-500">
                  <Clock className="w-4 h-4" />
                  <span>{project.deadline}</span>
                </div>
              </div>

              <div className="text-sm font-medium text-neutral-900">
                {project.progress}% complete
              </div>
            </div>

            <div className="w-full bg-neutral-100 rounded-full h-2">
              <div
                className="h-2 bg-sage rounded-full transition-all duration-500 ease-out"
                style={{ width: `${project.progress}%` }}
              />
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default SharedProjects;
```

## File: project/src/components/collaboration/TeamMembers.tsx
```typescript
import React from 'react';
import { Crown, Shield, User, MoreHorizontal } from 'lucide-react';

const TeamMembers = () => {
  const members = [
    {
      id: 1,
      name: 'Sarah Chen',
      role: 'Content Lead',
      avatar: 'https://images.pexels.com/photos/774909/pexels-photo-774909.jpeg?auto=compress&cs=tinysrgb&w=400',
      status: 'online',
      permissions: 'owner',
      lastActive: 'Just now',
    },
    {
      id: 2,
      name: 'Mike Johnson',
      role: 'Content Strategist',
      avatar: 'https://images.pexels.com/photos/91227/pexels-photo-91227.jpeg?auto=compress&cs=tinysrgb&w=400',
      status: 'online',
      permissions: 'admin',
      lastActive: '5 min ago',
    },
    {
      id: 3,
      name: 'Emma Davis',
      role: 'Designer',
      avatar: 'https://images.pexels.com/photos/1239291/pexels-photo-1239291.jpeg?auto=compress&cs=tinysrgb&w=400',
      status: 'away',
      permissions: 'editor',
      lastActive: '2 hours ago',
    },
    {
      id: 4,
      name: 'John Wilson',
      role: 'Video Producer',
      avatar: 'https://images.pexels.com/photos/220453/pexels-photo-220453.jpeg?auto=compress&cs=tinysrgb&w=400',
      status: 'offline',
      permissions: 'editor',
      lastActive: '1 day ago',
    },
    {
      id: 5,
      name: 'Lisa Park',
      role: 'Social Media Manager',
      avatar: 'https://images.pexels.com/photos/415829/pexels-photo-415829.jpeg?auto=compress&cs=tinysrgb&w=400',
      status: 'online',
      permissions: 'editor',
      lastActive: '30 min ago',
    },
  ];

  const handleMemberAction = (memberId: number, action: string) => {
    console.log(`${action} member:`, memberId);
    // Implement member management actions
  };
  const getPermissionIcon = (permission: string) => {
    switch (permission) {
      case 'owner':
        return <Crown className="w-3 h-3 text-warm-amber" />;
      case 'admin':
        return <Shield className="w-3 h-3 text-warm-blue" />;
      default:
        return <User className="w-3 h-3 text-neutral-500" />;
    }
  };

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'online':
        return 'bg-emerald-500';
      case 'away':
        return 'bg-amber-500';
      default:
        return 'bg-neutral-400';
    }
  };

  return (
    <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100">
      <div className="flex items-center justify-between mb-6">
        <h2 className="text-lg font-semibold text-neutral-900">Team Members</h2>
        <button 
          onClick={() => console.log('Manage team clicked')}
          className="text-sage hover:text-sage/80 text-sm font-medium transition-colors duration-200"
        >
          Manage Team
        </button>
      </div>

      <div className="space-y-3">
        {members.map((member, index) => (
          <div
            key={index}
            className="flex items-center justify-between p-3 rounded-xl hover:bg-neutral-50 transition-colors duration-200 group"
          >
            <div className="flex items-center space-x-3">
              <div className="relative">
                <img
                  src={member.avatar}
                  alt={member.name}
                  className="w-10 h-10 rounded-xl object-cover"
                />
                <div className={`absolute -bottom-1 -right-1 w-3 h-3 ${getStatusColor(member.status)} rounded-full border-2 border-white`} />
              </div>
              
              <div>
                <div className="flex items-center space-x-2">
                  <span className="font-medium text-neutral-900">{member.name}</span>
                  {getPermissionIcon(member.permissions)}
                </div>
                <div className="flex items-center space-x-2 text-sm text-neutral-500">
                  <span>{member.role}</span>
                  <span>•</span>
                  <span>{member.lastActive}</span>
                </div>
              </div>
            </div>

            <button 
              onClick={() => handleMemberAction(member.id, 'manage')}
              className="opacity-0 group-hover:opacity-100 transition-opacity duration-200 p-1 hover:bg-neutral-200 rounded-lg"
            >
              <MoreHorizontal className="w-4 h-4 text-neutral-500" />
            </button>
          </div>
        ))}
      </div>
    </div>
  );
};

export default TeamMembers;
```

## File: project/src/components/dashboard/ContentPillars.tsx
```typescript
import React from 'react';
import { Target, TrendingUp, Users, Lightbulb } from 'lucide-react';

const ContentPillars = () => {
  const pillars = [
    {
      name: 'Thought Leadership',
      icon: Lightbulb,
      progress: 75,
      count: 12,
      color: 'bg-sage',
    },
    {
      name: 'Product Education',
      icon: Target,
      progress: 60,
      count: 8,
      color: 'bg-warm-blue',
    },
    {
      name: 'Industry Insights',
      icon: TrendingUp,
      progress: 90,
      count: 15,
      color: 'bg-dusty-purple',
    },
    {
      name: 'Community Building',
      icon: Users,
      progress: 45,
      count: 6,
      color: 'bg-warm-amber',
    },
  ];

  return (
    <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100">
      <div className="flex items-center justify-between mb-6">
        <h2 className="text-lg font-semibold text-neutral-900">Content Pillars</h2>
        <button className="text-sage hover:text-sage/80 text-sm font-medium transition-colors duration-200">
          Manage
        </button>
      </div>

      <div className="space-y-4">
        {pillars.map((pillar, index) => (
          <div key={index} className="group">
            <div className="flex items-center justify-between mb-2">
              <div className="flex items-center space-x-3">
                <div className={`w-8 h-8 ${pillar.color} rounded-lg flex items-center justify-center`}>
                  <pillar.icon className="w-4 h-4 text-white" />
                </div>
                <span className="font-medium text-neutral-900">{pillar.name}</span>
              </div>
              <div className="flex items-center space-x-3">
                <span className="text-sm text-neutral-500">{pillar.count} pieces</span>
                <span className="text-sm font-medium text-neutral-700">{pillar.progress}%</span>
              </div>
            </div>
            <div className="w-full bg-neutral-100 rounded-full h-2">
              <div
                className={`h-2 ${pillar.color} rounded-full transition-all duration-500 ease-out`}
                style={{ width: `${pillar.progress}%` }}
              />
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default ContentPillars;
```

## File: project/src/components/dashboard/QuickActions.tsx
```typescript
import React from 'react';
import { Plus, Calendar, Lightbulb, FileText, BarChart3 } from 'lucide-react';
import { useNavigate } from 'react-router-dom';

const QuickActions = () => {
  const navigate = useNavigate();

  const actions = [
    {
      icon: Plus,
      label: 'New Content Idea',
      description: 'Capture inspiration',
      onClick: () => navigate('/ideation'),
      color: 'bg-sage',
    },
    {
      icon: Calendar,
      label: 'Schedule Content',
      description: 'Plan publication',
      onClick: () => navigate('/calendar'),
      color: 'bg-warm-blue',
    },
    {
      icon: FileText,
      label: 'Create Brief',
      description: 'Start new project',
      onClick: () => navigate('/strategy'),
      color: 'bg-dusty-purple',
    },
    {
      icon: BarChart3,
      label: 'View Analytics',
      description: 'Check performance',
      onClick: () => navigate('/analytics'),
      color: 'bg-warm-amber',
    },
  ];

  const handleActionClick = (action: any) => {
    console.log('Quick action clicked:', action.label);
    action.onClick();
  };
  return (
    <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100">
      <h2 className="text-base sm:text-lg font-semibold text-neutral-900 mb-4 sm:mb-6">Quick Actions</h2>
      
      <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 sm:gap-4">
        {actions.map((action, index) => (
          <button
            key={index}
            onClick={() => handleActionClick(action)}
            className="group p-3 sm:p-4 rounded-xl border border-neutral-200 hover:border-neutral-300 transition-all duration-250 text-left hover:shadow-soft"
          >
            <div className={`w-8 h-8 sm:w-10 sm:h-10 ${action.color} rounded-xl flex items-center justify-center mb-2 sm:mb-3 group-hover:scale-105 transition-transform duration-250`}>
              <action.icon className="w-5 h-5 text-white" />
            </div>
            <h3 className="text-sm sm:text-base font-medium text-neutral-900 mb-1">{action.label}</h3>
            <p className="text-xs sm:text-sm text-neutral-500">{action.description}</p>
          </button>
        ))}
      </div>
    </div>
  );
};

export default QuickActions;
```

## File: project/src/components/dashboard/RecentActivity.tsx
```typescript
import React from 'react';
import { FileText, Lightbulb, Calendar, Users } from 'lucide-react';

const RecentActivity = () => {
  const activities = [
    {
      type: 'content',
      icon: FileText,
      action: 'Created content brief',
      target: '"Product Launch Strategy"',
      time: '2 hours ago',
      color: 'text-sage',
    },
    {
      type: 'idea',
      icon: Lightbulb,
      action: 'Added new idea',
      target: '"Customer Success Stories"',
      time: '4 hours ago',
      color: 'text-warm-blue',
    },
    {
      type: 'schedule',
      icon: Calendar,
      action: 'Scheduled content',
      target: 'Instagram posts for next week',
      time: '6 hours ago',
      color: 'text-dusty-purple',
    },
    {
      type: 'team',
      icon: Users,
      action: 'Collaborated with',
      target: 'Design team on visual assets',
      time: '1 day ago',
      color: 'text-warm-amber',
    },
  ];

  return (
    <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100">
      <h2 className="text-lg font-semibold text-neutral-900 mb-6">Recent Activity</h2>
      
      <div className="space-y-4">
        {activities.map((activity, index) => (
          <div key={index} className="flex items-start space-x-3">
            <div className={`w-8 h-8 rounded-lg bg-neutral-100 flex items-center justify-center flex-shrink-0`}>
              <activity.icon className={`w-4 h-4 ${activity.color}`} />
            </div>
            <div className="flex-1 min-w-0">
              <p className="text-sm text-neutral-900">
                {activity.action} <span className="font-medium">{activity.target}</span>
              </p>
              <p className="text-xs text-neutral-500 mt-1">{activity.time}</p>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default RecentActivity;
```

## File: project/src/components/dashboard/UpcomingDeadlines.tsx
```typescript
import React from 'react';
import { Clock, AlertCircle, CheckCircle } from 'lucide-react';

const UpcomingDeadlines = () => {
  const deadlines = [
    {
      title: 'LinkedIn Article: "AI in Marketing"',
      date: 'Today',
      time: '2:00 PM',
      status: 'urgent',
    },
    {
      title: 'Blog Post: Product Update',
      date: 'Tomorrow',
      time: '10:00 AM',
      status: 'upcoming',
    },
    {
      title: 'Newsletter: Weekly Insights',
      date: 'Friday',
      time: '9:00 AM',
      status: 'upcoming',
    },
    {
      title: 'Social Media Campaign',
      date: 'Next Monday',
      time: 'All day',
      status: 'planned',
    },
  ];

  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'urgent':
        return <AlertCircle className="w-4 h-4 text-red-500" />;
      case 'upcoming':
        return <Clock className="w-4 h-4 text-amber-500" />;
      default:
        return <CheckCircle className="w-4 h-4 text-sage" />;
    }
  };

  const getStatusBg = (status: string) => {
    switch (status) {
      case 'urgent':
        return 'bg-red-50 border-red-200';
      case 'upcoming':
        return 'bg-amber-50 border-amber-200';
      default:
        return 'bg-sage/5 border-sage/20';
    }
  };

  return (
    <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100">
      <h2 className="text-lg font-semibold text-neutral-900 mb-6">Upcoming Deadlines</h2>
      
      <div className="space-y-3">
        {deadlines.map((deadline, index) => (
          <div
            key={index}
            className={`p-4 rounded-xl border transition-all duration-200 hover:shadow-soft ${getStatusBg(deadline.status)}`}
          >
            <div className="flex items-start justify-between">
              <div className="flex-1">
                <h3 className="font-medium text-neutral-900 mb-1">{deadline.title}</h3>
                <p className="text-sm text-neutral-600">{deadline.date} at {deadline.time}</p>
              </div>
              {getStatusIcon(deadline.status)}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default UpcomingDeadlines;
```

## File: project/src/components/ideation/IdeaBoard.tsx
```typescript
import React from 'react';
import { MoreHorizontal, Star, Clock, Tag } from 'lucide-react';

const IdeaBoard = () => {
  const ideas = [
    {
      id: 1,
      title: 'The Future of Remote Work',
      description: 'Exploring how distributed teams are reshaping the workplace and what it means for company culture.',
      tags: ['Remote Work', 'Future of Work', 'Culture'],
      priority: 'high',
      stage: 'research',
      pillar: 'Thought Leadership',
      createdAt: '2 days ago',
    },
    {
      id: 2,
      title: 'Customer Success Story: TechCorp',
      description: 'How TechCorp increased productivity by 40% using our platform. Include metrics and testimonials.',
      tags: ['Case Study', 'Customer Success', 'ROI'],
      priority: 'medium',
      stage: 'outline',
      pillar: 'Product Education',
      createdAt: '1 week ago',
    },
    {
      id: 3,
      title: 'AI in Content Marketing',
      description: 'Comprehensive guide on using AI tools for content creation, optimization, and distribution.',
      tags: ['AI', 'Content Marketing', 'Tools'],
      priority: 'high',
      stage: 'draft',
      pillar: 'Industry Insights',
      createdAt: '3 days ago',
    },
    {
      id: 4,
      title: 'Building Community Around Your Brand',
      description: 'Strategies for fostering genuine connections and engagement with your audience.',
      tags: ['Community', 'Engagement', 'Brand'],
      priority: 'low',
      stage: 'idea',
      pillar: 'Community Building',
      createdAt: '5 days ago',
    },
  ];

  const getPriorityColor = (priority: string) => {
    switch (priority) {
      case 'high':
        return 'bg-red-100 text-red-700 border-red-200';
      case 'medium':
        return 'bg-amber-100 text-amber-700 border-amber-200';
      case 'low':
        return 'bg-blue-100 text-blue-700 border-blue-200';
      default:
        return 'bg-neutral-100 text-neutral-700 border-neutral-200';
    }
  };

  const getStageColor = (stage: string) => {
    switch (stage) {
      case 'idea':
        return 'bg-neutral-100 text-neutral-600';
      case 'research':
        return 'bg-blue-100 text-blue-600';
      case 'outline':
        return 'bg-purple-100 text-purple-600';
      case 'draft':
        return 'bg-sage/10 text-sage';
      default:
        return 'bg-neutral-100 text-neutral-600';
    }
  };

  return (
    <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100">
      <div className="flex items-center justify-between mb-6">
        <h2 className="text-lg font-semibold text-neutral-900">Idea Board</h2>
        <div className="flex items-center space-x-2">
          <button className="text-neutral-500 hover:text-neutral-700 transition-colors duration-200">
            <Star className="w-4 h-4" />
          </button>
          <button className="text-neutral-500 hover:text-neutral-700 transition-colors duration-200">
            <MoreHorizontal className="w-4 h-4" />
          </button>
        </div>
      </div>

      <div className="space-y-4">
        {ideas.map((idea) => (
          <div
            key={idea.id}
            className="p-4 border border-neutral-200 rounded-xl hover:border-neutral-300 transition-all duration-200 hover:shadow-soft group"
          >
            <div className="flex items-start justify-between mb-3">
              <div className="flex-1">
                <h3 className="font-semibold text-neutral-900 mb-2 group-hover:text-sage transition-colors duration-200">
                  {idea.title}
                </h3>
                <p className="text-neutral-600 text-sm mb-3 line-clamp-2">
                  {idea.description}
                </p>
              </div>
              <button className="opacity-0 group-hover:opacity-100 transition-opacity duration-200 p-1 hover:bg-neutral-100 rounded-lg">
                <MoreHorizontal className="w-4 h-4 text-neutral-500" />
              </button>
            </div>

            <div className="flex items-center justify-between">
              <div className="flex items-center space-x-2">
                <span className={`px-2 py-1 rounded-lg text-xs font-medium border ${getPriorityColor(idea.priority)}`}>
                  {idea.priority}
                </span>
                <span className={`px-2 py-1 rounded-lg text-xs font-medium ${getStageColor(idea.stage)}`}>
                  {idea.stage}
                </span>
              </div>
              <div className="flex items-center text-xs text-neutral-500">
                <Clock className="w-3 h-3 mr-1" />
                {idea.createdAt}
              </div>
            </div>

            <div className="flex items-center justify-between mt-3 pt-3 border-t border-neutral-100">
              <div className="flex flex-wrap gap-1">
                {idea.tags.slice(0, 3).map((tag, index) => (
                  <span
                    key={index}
                    className="inline-flex items-center px-2 py-1 rounded-lg bg-neutral-100 text-neutral-600 text-xs"
                  >
                    <Tag className="w-3 h-3 mr-1" />
                    {tag}
                  </span>
                ))}
                {idea.tags.length > 3 && (
                  <span className="text-xs text-neutral-500">+{idea.tags.length - 3} more</span>
                )}
              </div>
              <span className="text-xs text-neutral-500 font-medium">{idea.pillar}</span>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default IdeaBoard;
```

## File: project/src/components/ideation/IdeaCapture.tsx
```typescript
import React, { useState } from 'react';
import { X, Save, Lightbulb, Tag, Target } from 'lucide-react';

interface IdeaCaptureProps {
  onClose: () => void;
}

const IdeaCapture: React.FC<IdeaCaptureProps> = ({ onClose }) => {
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [tags, setTags] = useState('');
  const [pillar, setPillar] = useState('');
  const [priority, setPriority] = useState('medium');

  const pillars = ['Thought Leadership', 'Product Education', 'Industry Insights', 'Community Building'];

  const handleSave = () => {
    if (!title.trim()) {
      alert('Please enter a title for your idea');
      return;
    }
    
    const newIdea = {
      title,
      description,
      tags: tags.split(',').map(tag => tag.trim()).filter(Boolean),
      pillar,
      priority,
      createdAt: new Date().toISOString(),
    };
    
    console.log('Saving new idea:', newIdea);
    // Here you would typically save to your state management or API
    
    onClose();
  };
  return (
    <div className="fixed inset-0 bg-black/20 backdrop-blur-sm flex items-center justify-center z-50 p-4">
      <div className="bg-white rounded-2xl p-6 w-full max-w-2xl shadow-xl border border-neutral-200">
        <div className="flex items-center justify-between mb-6">
          <div className="flex items-center space-x-3">
            <div className="w-10 h-10 bg-sage/10 rounded-xl flex items-center justify-center">
              <Lightbulb className="w-5 h-5 text-sage" />
            </div>
            <h2 className="text-xl font-semibold text-neutral-900">Capture New Idea</h2>
          </div>
          <button
            onClick={onClose}
            className="p-2 hover:bg-neutral-100 rounded-lg transition-colors duration-200"
          >
            <X className="w-5 h-5 text-neutral-500" />
          </button>
        </div>

        <div className="space-y-6">
          <div>
            <label className="block text-sm font-medium text-neutral-700 mb-2">
              Idea Title
            </label>
            <input
              type="text"
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              placeholder="What's your content idea?"
              className="w-full px-4 py-3 border border-neutral-200 rounded-xl focus:ring-2 focus:ring-sage/20 focus:border-sage transition-all duration-200"
              autoFocus
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-neutral-700 mb-2">
              Description
            </label>
            <textarea
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="Describe your idea in detail..."
              rows={4}
              className="w-full px-4 py-3 border border-neutral-200 rounded-xl focus:ring-2 focus:ring-sage/20 focus:border-sage transition-all duration-200 resize-none"
            />
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <label className="block text-sm font-medium text-neutral-700 mb-2">
                Content Pillar
              </label>
              <select
                value={pillar}
                onChange={(e) => setPillar(e.target.value)}
                className="w-full px-4 py-3 border border-neutral-200 rounded-xl focus:ring-2 focus:ring-sage/20 focus:border-sage transition-all duration-200"
              >
                <option value="">Select pillar...</option>
                {pillars.map((p) => (
                  <option key={p} value={p}>{p}</option>
                ))}
              </select>
            </div>

            <div>
              <label className="block text-sm font-medium text-neutral-700 mb-2">
                Priority
              </label>
              <select
                value={priority}
                onChange={(e) => setPriority(e.target.value)}
                className="w-full px-4 py-3 border border-neutral-200 rounded-xl focus:ring-2 focus:ring-sage/20 focus:border-sage transition-all duration-200"
              >
                <option value="low">Low</option>
                <option value="medium">Medium</option>
                <option value="high">High</option>
              </select>
            </div>
          </div>

          <div>
            <label className="block text-sm font-medium text-neutral-700 mb-2">
              Tags
            </label>
            <input
              type="text"
              value={tags}
              onChange={(e) => setTags(e.target.value)}
              placeholder="Add tags separated by commas..."
              className="w-full px-4 py-3 border border-neutral-200 rounded-xl focus:ring-2 focus:ring-sage/20 focus:border-sage transition-all duration-200"
            />
          </div>
        </div>

        <div className="flex items-center justify-end space-x-3 mt-8 pt-6 border-t border-neutral-100">
          <button
            onClick={onClose}
            className="px-6 py-3 border border-neutral-200 rounded-xl font-medium text-neutral-700 hover:bg-neutral-50 transition-colors duration-200"
          >
            Cancel
          </button>
          <button 
            onClick={handleSave}
            className="bg-sage text-white px-6 py-3 rounded-xl font-medium hover:bg-sage/90 transition-colors duration-200 flex items-center space-x-2 shadow-soft"
          >
            <Save className="w-4 h-4" />
            <span>Save Idea</span>
          </button>
        </div>
      </div>
    </div>
  );
};

export default IdeaCapture;
```

## File: project/src/components/ideation/TopicClusters.tsx
```typescript
import React from 'react';
import { Hash, TrendingUp } from 'lucide-react';

const TopicClusters = () => {
  const clusters = [
    {
      name: 'AI & Automation',
      count: 12,
      trending: true,
      ideas: ['AI in Marketing', 'Automation Tools', 'ChatGPT for Business', 'Machine Learning Basics'],
    },
    {
      name: 'Remote Work',
      count: 8,
      trending: false,
      ideas: ['Remote Team Building', 'Digital Nomad Life', 'Virtual Meetings', 'Work-Life Balance'],
    },
    {
      name: 'Productivity',
      count: 15,
      trending: true,
      ideas: ['Time Management', 'Focus Techniques', 'Tool Reviews', 'Workflow Optimization'],
    },
    {
      name: 'Industry Trends',
      count: 6,
      trending: false,
      ideas: ['Market Analysis', 'Competitor Research', 'Future Predictions', 'Technology Adoption'],
    },
  ];

  return (
    <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100">
      <div className="flex items-center justify-between mb-6">
        <h2 className="text-lg font-semibold text-neutral-900">Topic Clusters</h2>
        <button className="text-sage hover:text-sage/80 text-sm font-medium transition-colors duration-200">
          Manage
        </button>
      </div>

      <div className="space-y-4">
        {clusters.map((cluster, index) => (
          <div
            key={index}
            className="p-4 border border-neutral-200 rounded-xl hover:border-neutral-300 transition-all duration-200 hover:shadow-soft group"
          >
            <div className="flex items-center justify-between mb-3">
              <div className="flex items-center space-x-2">
                <Hash className="w-4 h-4 text-neutral-500" />
                <h3 className="font-medium text-neutral-900">{cluster.name}</h3>
                {cluster.trending && (
                  <div className="flex items-center space-x-1">
                    <TrendingUp className="w-3 h-3 text-emerald-500" />
                    <span className="text-xs text-emerald-600 font-medium">Trending</span>
                  </div>
                )}
              </div>
              <span className="text-sm text-neutral-500 font-medium">{cluster.count} ideas</span>
            </div>

            <div className="space-y-2">
              {cluster.ideas.slice(0, 3).map((idea, ideaIndex) => (
                <div
                  key={ideaIndex}
                  className="text-sm text-neutral-600 p-2 bg-neutral-50 rounded-lg hover:bg-neutral-100 transition-colors duration-200 cursor-pointer"
                >
                  {idea}
                </div>
              ))}
              {cluster.ideas.length > 3 && (
                <div className="text-xs text-neutral-500 text-center py-1">
                  +{cluster.ideas.length - 3} more ideas
                </div>
              )}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default TopicClusters;
```

## File: project/src/components/library/AssetGrid.tsx
```typescript
import React from 'react';
import { FileText, Image, Video, File, MoreHorizontal, Download, Star } from 'lucide-react';

const AssetGrid = () => {
  const assets = [
    {
      id: 1,
      name: 'Product Launch Blog Post.docx',
      type: 'document',
      size: '2.4 MB',
      modified: '2 days ago',
      pillar: 'Product Education',
      thumbnail: null,
      starred: false,
    },
    {
      id: 2,
      name: 'Brand Guidelines Template.pdf',
      type: 'document',
      size: '1.8 MB',
      modified: '1 week ago',
      pillar: 'Brand',
      thumbnail: null,
      starred: true,
    },
    {
      id: 3,
      name: 'Hero Image - Homepage.jpg',
      type: 'image',
      size: '4.2 MB',
      modified: '3 days ago',
      pillar: 'Visual Assets',
      thumbnail: 'https://images.pexels.com/photos/3184298/pexels-photo-3184298.jpeg?auto=compress&cs=tinysrgb&w=400',
      starred: false,
    },
    {
      id: 4,
      name: 'Product Demo Video.mp4',
      type: 'video',
      size: '45.6 MB',
      modified: '5 days ago',
      pillar: 'Product Education',
      thumbnail: 'https://images.pexels.com/photos/3184339/pexels-photo-3184339.jpeg?auto=compress&cs=tinysrgb&w=400',
      starred: true,
    },
    {
      id: 5,
      name: 'Social Media Templates.sketch',
      type: 'design',
      size: '12.3 MB',
      modified: '1 week ago',
      pillar: 'Visual Assets',
      thumbnail: null,
      starred: false,
    },
    {
      id: 6,
      name: 'Customer Interview Notes.txt',
      type: 'document',
      size: '0.8 MB',
      modified: '4 days ago',
      pillar: 'Research',
      thumbnail: null,
      starred: false,
    },
  ];

  const handleDownload = (asset: any) => {
    console.log('Downloading asset:', asset.name);
    // Implement download logic
  };

  const handleStar = (assetId: number) => {
    console.log('Toggling star for asset:', assetId);
    // Implement star toggle logic
  };
  const getTypeIcon = (type: string) => {
    switch (type) {
      case 'document':
        return <FileText className="w-8 h-8 text-warm-blue" />;
      case 'image':
        return <Image className="w-8 h-8 text-soft-emerald" />;
      case 'video':
        return <Video className="w-8 h-8 text-dusty-purple" />;
      case 'design':
        return <File className="w-8 h-8 text-warm-amber" />;
      default:
        return <File className="w-8 h-8 text-neutral-500" />;
    }
  };

  return (
    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
      {assets.map((asset) => (
        <div
          key={asset.id}
          className="bg-white rounded-xl border border-neutral-200 hover:border-neutral-300 transition-all duration-200 hover:shadow-soft group overflow-hidden"
        >
          {/* Thumbnail */}
          <div className="aspect-video bg-neutral-50 flex items-center justify-center relative overflow-hidden">
            {asset.thumbnail ? (
              <img
                src={asset.thumbnail}
                alt={asset.name}
                className="w-full h-full object-cover"
              />
            ) : (
              <div className="flex items-center justify-center">
                {getTypeIcon(asset.type)}
              </div>
            )}
            
            {/* Overlay */}
            <div className="absolute inset-0 bg-black/0 group-hover:bg-black/10 transition-all duration-200 flex items-center justify-center opacity-0 group-hover:opacity-100">
              <div className="flex items-center space-x-2">
                <button 
                  onClick={() => handleDownload(asset)}
                  className="p-2 bg-white/90 rounded-lg hover:bg-white transition-colors duration-200"
                >
                  <Download className="w-4 h-4 text-neutral-700" />
                </button>
                <button 
                  onClick={() => handleStar(asset.id)}
                  className="p-2 bg-white/90 rounded-lg hover:bg-white transition-colors duration-200"
                >
                  <Star className={`w-4 h-4 ${asset.starred ? 'text-amber-500 fill-amber-500' : 'text-neutral-700'}`} />
                </button>
              </div>
            </div>
          </div>

          {/* Content */}
          <div className="p-4">
            <div className="flex items-start justify-between mb-2">
              <h3 className="font-medium text-neutral-900 text-sm line-clamp-2 flex-1">
                {asset.name}
              </h3>
              <button className="opacity-0 group-hover:opacity-100 transition-opacity duration-200 p-1 hover:bg-neutral-100 rounded-lg ml-2">
                <MoreHorizontal className="w-4 h-4 text-neutral-500" />
              </button>
            </div>

            <div className="flex items-center justify-between text-xs text-neutral-500 mb-2">
              <span>{asset.size}</span>
              <span>{asset.modified}</span>
            </div>

            <div className="inline-block px-2 py-1 bg-sage/10 text-sage rounded-lg text-xs font-medium">
              {asset.pillar}
            </div>
          </div>
        </div>
      ))}
    </div>
  );
};

export default AssetGrid;
```

## File: project/src/components/library/AssetList.tsx
```typescript
import React from 'react';
import { FileText, Image, Video, File, MoreHorizontal, Download, Star, Calendar } from 'lucide-react';

const AssetList = () => {
  const assets = [
    {
      id: 1,
      name: 'Product Launch Blog Post.docx',
      type: 'document',
      size: '2.4 MB',
      modified: '2024-01-15',
      pillar: 'Product Education',
      author: 'Sarah Chen',
    },
    {
      id: 2,
      name: 'Brand Guidelines Template.pdf',
      type: 'document',
      size: '1.8 MB',
      modified: '2024-01-10',
      pillar: 'Brand',
      author: 'Mike Johnson',
    },
    {
      id: 3,
      name: 'Hero Image - Homepage.jpg',
      type: 'image',
      size: '4.2 MB',
      modified: '2024-01-12',
      pillar: 'Visual Assets',
      author: 'Emma Davis',
    },
    {
      id: 4,
      name: 'Product Demo Video.mp4',
      type: 'video',
      size: '45.6 MB',
      modified: '2024-01-08',
      pillar: 'Product Education',
      author: 'John Wilson',
    },
    {
      id: 5,
      name: 'Social Media Templates.sketch',
      type: 'design',
      size: '12.3 MB',
      modified: '2024-01-05',
      pillar: 'Visual Assets',
      author: 'Emma Davis',
    },
  ];

  const getTypeIcon = (type: string) => {
    switch (type) {
      case 'document':
        return <FileText className="w-5 h-5 text-warm-blue" />;
      case 'image':
        return <Image className="w-5 h-5 text-soft-emerald" />;
      case 'video':
        return <Video className="w-5 h-5 text-dusty-purple" />;
      case 'design':
        return <File className="w-5 h-5 text-warm-amber" />;
      default:
        return <File className="w-5 h-5 text-neutral-500" />;
    }
  };

  return (
    <div className="bg-white rounded-2xl shadow-soft border border-neutral-100 overflow-hidden">
      {/* Header */}
      <div className="px-6 py-4 border-b border-neutral-100 bg-neutral-50">
        <div className="grid grid-cols-12 gap-4 text-sm font-medium text-neutral-600">
          <div className="col-span-5">Name</div>
          <div className="col-span-2">Size</div>
          <div className="col-span-2">Modified</div>
          <div className="col-span-2">Author</div>
          <div className="col-span-1"></div>
        </div>
      </div>

      {/* Assets */}
      <div className="divide-y divide-neutral-100">
        {assets.map((asset) => (
          <div
            key={asset.id}
            className="px-6 py-4 hover:bg-neutral-50 transition-colors duration-200 group"
          >
            <div className="grid grid-cols-12 gap-4 items-center">
              <div className="col-span-5 flex items-center space-x-3">
                {getTypeIcon(asset.type)}
                <div className="flex-1 min-w-0">
                  <div className="font-medium text-neutral-900 truncate">{asset.name}</div>
                  <div className="inline-block px-2 py-1 bg-sage/10 text-sage rounded-lg text-xs font-medium mt-1">
                    {asset.pillar}
                  </div>
                </div>
              </div>
              
              <div className="col-span-2 text-sm text-neutral-600">{asset.size}</div>
              
              <div className="col-span-2 text-sm text-neutral-600 flex items-center space-x-1">
                <Calendar className="w-3 h-3" />
                <span>{asset.modified}</span>
              </div>
              
              <div className="col-span-2 text-sm text-neutral-600">{asset.author}</div>
              
              <div className="col-span-1 flex items-center justify-end space-x-1">
                <button className="opacity-0 group-hover:opacity-100 transition-opacity duration-200 p-1 hover:bg-neutral-200 rounded-lg">
                  <Download className="w-4 h-4 text-neutral-500" />
                </button>
                <button className="opacity-0 group-hover:opacity-100 transition-opacity duration-200 p-1 hover:bg-neutral-200 rounded-lg">
                  <Star className="w-4 h-4 text-neutral-500" />
                </button>
                <button className="opacity-0 group-hover:opacity-100 transition-opacity duration-200 p-1 hover:bg-neutral-200 rounded-lg">
                  <MoreHorizontal className="w-4 h-4 text-neutral-500" />
                </button>
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default AssetList;
```

## File: project/src/components/library/FolderTree.tsx
```typescript
import React, { useState } from 'react';
import { Folder, FolderOpen, ChevronRight, ChevronDown } from 'lucide-react';

const FolderTree = () => {
  const [expandedFolders, setExpandedFolders] = useState<Set<string>>(new Set(['content-pillars']));

  const folders = [
    {
      id: 'content-pillars',
      name: 'Content Pillars',
      children: [
        { id: 'thought-leadership', name: 'Thought Leadership', count: 23 },
        { id: 'product-education', name: 'Product Education', count: 18 },
        { id: 'industry-insights', name: 'Industry Insights', count: 15 },
        { id: 'community-building', name: 'Community Building', count: 12 },
      ],
    },
    {
      id: 'templates',
      name: 'Templates',
      children: [
        { id: 'blog-templates', name: 'Blog Templates', count: 8 },
        { id: 'social-templates', name: 'Social Templates', count: 12 },
        { id: 'email-templates', name: 'Email Templates', count: 6 },
      ],
    },
    {
      id: 'assets',
      name: 'Visual Assets',
      children: [
        { id: 'images', name: 'Images', count: 45 },
        { id: 'videos', name: 'Videos', count: 12 },
        { id: 'graphics', name: 'Graphics', count: 28 },
      ],
    },
    {
      id: 'research',
      name: 'Research & Data',
      children: [
        { id: 'market-research', name: 'Market Research', count: 7 },
        { id: 'competitor-analysis', name: 'Competitor Analysis', count: 9 },
        { id: 'customer-insights', name: 'Customer Insights', count: 14 },
      ],
    },
  ];

  const toggleFolder = (folderId: string) => {
    const newExpanded = new Set(expandedFolders);
    if (newExpanded.has(folderId)) {
      newExpanded.delete(folderId);
    } else {
      newExpanded.add(folderId);
    }
    setExpandedFolders(newExpanded);
  };

  return (
    <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100">
      <h2 className="text-lg font-semibold text-neutral-900 mb-4">Library Structure</h2>
      
      <div className="space-y-2">
        {folders.map((folder) => (
          <div key={folder.id}>
            <button
              onClick={() => toggleFolder(folder.id)}
              className="w-full flex items-center space-x-2 p-2 rounded-lg hover:bg-neutral-50 transition-colors duration-200 text-left"
            >
              {expandedFolders.has(folder.id) ? (
                <ChevronDown className="w-4 h-4 text-neutral-500" />
              ) : (
                <ChevronRight className="w-4 h-4 text-neutral-500" />
              )}
              {expandedFolders.has(folder.id) ? (
                <FolderOpen className="w-4 h-4 text-sage" />
              ) : (
                <Folder className="w-4 h-4 text-neutral-500" />
              )}
              <span className="font-medium text-neutral-900">{folder.name}</span>
            </button>

            {expandedFolders.has(folder.id) && (
              <div className="ml-6 mt-1 space-y-1">
                {folder.children.map((child) => (
                  <button
                    key={child.id}
                    className="w-full flex items-center justify-between p-2 rounded-lg hover:bg-neutral-50 transition-colors duration-200 text-left group"
                  >
                    <div className="flex items-center space-x-2">
                      <Folder className="w-4 h-4 text-neutral-400" />
                      <span className="text-sm text-neutral-700 group-hover:text-neutral-900">
                        {child.name}
                      </span>
                    </div>
                    <span className="text-xs text-neutral-500">{child.count}</span>
                  </button>
                ))}
              </div>
            )}
          </div>
        ))}
      </div>
    </div>
  );
};

export default FolderTree;
```

## File: project/src/components/strategy/ContentBriefs.tsx
```typescript
import React from 'react';
import { Plus, FileText, Clock, Users, Target } from 'lucide-react';

const ContentBriefs = () => {
  const briefs = [
    {
      title: 'Q1 Product Launch Campaign',
      description: 'Comprehensive content strategy for new feature rollout',
      status: 'active',
      deadline: '2 weeks',
      assignedTo: ['Sarah', 'Mike'],
      pillar: 'Product Education',
      progress: 75,
    },
    {
      title: 'Thought Leadership Series',
      description: 'Industry insights and predictions for 2024',
      status: 'review',
      deadline: '1 week',
      assignedTo: ['Sarah'],
      pillar: 'Thought Leadership',
      progress: 90,
    },
    {
      title: 'Customer Success Stories',
      description: 'Case studies highlighting customer achievements',
      status: 'draft',
      deadline: '3 weeks',
      assignedTo: ['Emma', 'John'],
      pillar: 'Community Building',
      progress: 40,
    },
  ];

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'active':
        return 'bg-sage/10 text-sage border-sage/20';
      case 'review':
        return 'bg-amber-100 text-amber-700 border-amber-200';
      case 'draft':
        return 'bg-blue-100 text-blue-700 border-blue-200';
      default:
        return 'bg-neutral-100 text-neutral-700 border-neutral-200';
    }
  };

  return (
    <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100">
      <div className="flex items-center justify-between mb-6">
        <h2 className="text-lg font-semibold text-neutral-900">Content Briefs</h2>
        <button className="bg-sage text-white px-4 py-2 rounded-xl font-medium hover:bg-sage/90 transition-colors duration-200 flex items-center space-x-2 text-sm">
          <Plus className="w-4 h-4" />
          <span>New Brief</span>
        </button>
      </div>

      <div className="space-y-4">
        {briefs.map((brief, index) => (
          <div
            key={index}
            className="p-4 border border-neutral-200 rounded-xl hover:border-neutral-300 transition-all duration-200 hover:shadow-soft"
          >
            <div className="flex items-start justify-between mb-3">
              <div className="flex-1">
                <div className="flex items-center space-x-3 mb-2">
                  <h3 className="font-semibold text-neutral-900">{brief.title}</h3>
                  <span className={`px-2 py-1 rounded-lg text-xs font-medium border ${getStatusColor(brief.status)}`}>
                    {brief.status}
                  </span>
                </div>
                <p className="text-neutral-600 text-sm mb-3">{brief.description}</p>
              </div>
            </div>

            <div className="flex items-center justify-between mb-3">
              <div className="flex items-center space-x-4 text-sm text-neutral-500">
                <div className="flex items-center space-x-1">
                  <Clock className="w-4 h-4" />
                  <span>Due in {brief.deadline}</span>
                </div>
                <div className="flex items-center space-x-1">
                  <Users className="w-4 h-4" />
                  <span>{brief.assignedTo.join(', ')}</span>
                </div>
                <div className="flex items-center space-x-1">
                  <Target className="w-4 h-4" />
                  <span>{brief.pillar}</span>
                </div>
              </div>
            </div>

            <div className="flex items-center justify-between">
              <div className="flex-1 mr-4">
                <div className="flex items-center justify-between text-sm mb-1">
                  <span className="text-neutral-600">Progress</span>
                  <span className="font-medium text-neutral-900">{brief.progress}%</span>
                </div>
                <div className="w-full bg-neutral-100 rounded-full h-2">
                  <div
                    className="h-2 bg-sage rounded-full transition-all duration-500 ease-out"
                    style={{ width: `${brief.progress}%` }}
                  />
                </div>
              </div>
              <button className="text-sage hover:text-sage/80 text-sm font-medium transition-colors duration-200">
                View Details
              </button>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default ContentBriefs;
```

## File: project/src/components/strategy/ContentPillarsStrategy.tsx
```typescript
import React from 'react';
import { Target, TrendingUp, Users, Lightbulb, MoreHorizontal } from 'lucide-react';

const ContentPillarsStrategy = () => {
  const pillars = [
    {
      name: 'Thought Leadership',
      icon: Lightbulb,
      description: 'Industry insights, predictions, and expert opinions to establish authority',
      targetPercentage: 30,
      currentPercentage: 32,
      contentTypes: ['Blog Posts', 'LinkedIn Articles', 'Webinars'],
      kpis: ['Brand Awareness', 'Expert Recognition', 'Speaking Opportunities'],
      color: 'bg-sage',
    },
    {
      name: 'Product Education',
      icon: Target,
      description: 'Educational content about features, benefits, and use cases',
      targetPercentage: 40,
      currentPercentage: 35,
      contentTypes: ['Tutorials', 'Feature Demos', 'Use Cases'],
      kpis: ['Product Adoption', 'Feature Usage', 'Customer Education'],
      color: 'bg-warm-blue',
    },
    {
      name: 'Industry Insights',
      icon: TrendingUp,
      description: 'Market trends, research findings, and data-driven analysis',
      targetPercentage: 20,
      currentPercentage: 23,
      contentTypes: ['Research Reports', 'Trend Analysis', 'Data Stories'],
      kpis: ['Thought Leadership', 'Media Mentions', 'Content Shares'],
      color: 'bg-dusty-purple',
    },
    {
      name: 'Community Building',
      icon: Users,
      description: 'Content that fosters connection and engagement with audience',
      targetPercentage: 10,
      currentPercentage: 10,
      contentTypes: ['Community Stories', 'Behind-the-Scenes', 'User-Generated Content'],
      kpis: ['Community Growth', 'Engagement Rate', 'User Participation'],
      color: 'bg-warm-amber',
    },
  ];

  return (
    <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100">
      <div className="flex items-center justify-between mb-6">
        <h2 className="text-lg font-semibold text-neutral-900">Content Pillar Strategy</h2>
        <button className="text-sage hover:text-sage/80 text-sm font-medium transition-colors duration-200">
          Edit Strategy
        </button>
      </div>

      <div className="space-y-6">
        {pillars.map((pillar, index) => (
          <div
            key={index}
            className="p-5 border border-neutral-200 rounded-xl hover:border-neutral-300 transition-all duration-200"
          >
            <div className="flex items-start justify-between mb-4">
              <div className="flex items-center space-x-3">
                <div className={`w-10 h-10 ${pillar.color} rounded-xl flex items-center justify-center`}>
                  <pillar.icon className="w-5 h-5 text-white" />
                </div>
                <div>
                  <h3 className="font-semibold text-neutral-900">{pillar.name}</h3>
                  <p className="text-sm text-neutral-600 mt-1">{pillar.description}</p>
                </div>
              </div>
              <button className="p-1 hover:bg-neutral-100 rounded-lg transition-colors duration-200">
                <MoreHorizontal className="w-4 h-4 text-neutral-500" />
              </button>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mb-4">
              <div>
                <div className="text-sm text-neutral-600 mb-2">Content Distribution</div>
                <div className="flex items-center space-x-3">
                  <div className="flex-1">
                    <div className="flex items-center justify-between text-sm mb-1">
                      <span>Target: {pillar.targetPercentage}%</span>
                      <span>Current: {pillar.currentPercentage}%</span>
                    </div>
                    <div className="w-full bg-neutral-100 rounded-full h-2">
                      <div
                        className={`h-2 ${pillar.color} rounded-full transition-all duration-500 ease-out`}
                        style={{ width: `${(pillar.currentPercentage / pillar.targetPercentage) * 100}%` }}
                      />
                    </div>
                  </div>
                </div>
              </div>

              <div>
                <div className="text-sm text-neutral-600 mb-2">Content Types</div>
                <div className="flex flex-wrap gap-1">
                  {pillar.contentTypes.map((type, typeIndex) => (
                    <span
                      key={typeIndex}
                      className="px-2 py-1 bg-neutral-100 text-neutral-600 rounded-lg text-xs"
                    >
                      {type}
                    </span>
                  ))}
                </div>
              </div>
            </div>

            <div>
              <div className="text-sm text-neutral-600 mb-2">Key Performance Indicators</div>
              <div className="flex flex-wrap gap-1">
                {pillar.kpis.map((kpi, kpiIndex) => (
                  <span
                    key={kpiIndex}
                    className="px-2 py-1 bg-sage/5 text-sage border border-sage/20 rounded-lg text-xs font-medium"
                  >
                    {kpi}
                  </span>
                ))}
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default ContentPillarsStrategy;
```

## File: project/src/components/strategy/StrategicGoals.tsx
```typescript
import React from 'react';
import { Target, TrendingUp, Calendar, CheckCircle } from 'lucide-react';

const StrategicGoals = () => {
  const goals = [
    {
      title: 'Brand Awareness',
      target: '50K impressions',
      current: '38K',
      progress: 76,
      deadline: 'End of Q1',
      status: 'on-track',
    },
    {
      title: 'Lead Generation',
      target: '200 MQLs',
      current: '156',
      progress: 78,
      deadline: 'End of Q1',
      status: 'on-track',
    },
    {
      title: 'Thought Leadership',
      target: '10 speaking events',
      current: '7',
      progress: 70,
      deadline: 'End of Q2',
      status: 'at-risk',
    },
    {
      title: 'Community Growth',
      target: '5K followers',
      current: '4.2K',
      progress: 84,
      deadline: 'End of Q1',
      status: 'ahead',
    },
  ];

  const getStatusIcon = (status: string) => {
    switch (status) {
      case 'ahead':
        return <TrendingUp className="w-4 h-4 text-soft-emerald" />;
      case 'on-track':
        return <CheckCircle className="w-4 h-4 text-sage" />;
      case 'at-risk':
        return <Target className="w-4 h-4 text-warm-amber" />;
      default:
        return <Target className="w-4 h-4 text-neutral-500" />;
    }
  };

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'ahead':
        return 'text-soft-emerald';
      case 'on-track':
        return 'text-sage';
      case 'at-risk':
        return 'text-warm-amber';
      default:
        return 'text-neutral-600';
    }
  };

  const getProgressColor = (status: string) => {
    switch (status) {
      case 'ahead':
        return 'bg-soft-emerald';
      case 'on-track':
        return 'bg-sage';
      case 'at-risk':
        return 'bg-warm-amber';
      default:
        return 'bg-neutral-400';
    }
  };

  return (
    <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100">
      <div className="flex items-center justify-between mb-6">
        <h2 className="text-lg font-semibold text-neutral-900">Strategic Goals</h2>
        <button className="text-sage hover:text-sage/80 text-sm font-medium transition-colors duration-200">
          Edit Goals
        </button>
      </div>

      <div className="space-y-5">
        {goals.map((goal, index) => (
          <div
            key={index}
            className="p-4 border border-neutral-200 rounded-xl hover:border-neutral-300 transition-all duration-200"
          >
            <div className="flex items-center justify-between mb-3">
              <h3 className="font-medium text-neutral-900">{goal.title}</h3>
              <div className="flex items-center space-x-1">
                {getStatusIcon(goal.status)}
                <span className={`text-xs font-medium capitalize ${getStatusColor(goal.status)}`}>
                  {goal.status.replace('-', ' ')}
                </span>
              </div>
            </div>

            <div className="flex items-center justify-between text-sm text-neutral-600 mb-3">
              <span>{goal.current} / {goal.target}</span>
              <span>{goal.progress}%</span>
            </div>

            <div className="w-full bg-neutral-100 rounded-full h-2 mb-3">
              <div
                className={`h-2 ${getProgressColor(goal.status)} rounded-full transition-all duration-500 ease-out`}
                style={{ width: `${goal.progress}%` }}
              />
            </div>

            <div className="flex items-center text-xs text-neutral-500">
              <Calendar className="w-3 h-3 mr-1" />
              Due {goal.deadline}
            </div>
          </div>
        ))}
      </div>

      <div className="mt-6 pt-6 border-t border-neutral-100">
        <div className="text-center">
          <div className="text-2xl font-bold text-neutral-900 mb-1">77%</div>
          <div className="text-sm text-neutral-600">Overall Goal Progress</div>
          <div className="w-full bg-neutral-100 rounded-full h-2 mt-3">
            <div className="h-2 bg-sage rounded-full transition-all duration-500 ease-out" style={{ width: '77%' }} />
          </div>
        </div>
      </div>
    </div>
  );
};

export default StrategicGoals;
```

## File: project/src/components/Navigation.tsx
```typescript
import React from 'react';
import { useState } from 'react';
import { NavLink, useLocation } from 'react-router-dom';
import { 
  Calendar, 
  Lightbulb, 
  Target, 
  FolderOpen, 
  BarChart3, 
  Users, 
  Home,
  PenTool
} from 'lucide-react';

const Navigation = () => {
  const location = useLocation();
  const [isMobileMenuOpen, setIsMobileMenuOpen] = useState(false);

  const navItems = [
    { path: '/', icon: Home, label: 'Dashboard' },
    { path: '/calendar', icon: Calendar, label: 'Calendar' },
    { path: '/ideation', icon: Lightbulb, label: 'Ideation' },
    { path: '/strategy', icon: Target, label: 'Strategy' },
    { path: '/library', icon: FolderOpen, label: 'Library' },
    { path: '/analytics', icon: BarChart3, label: 'Analytics' },
    { path: '/collaboration', icon: Users, label: 'Team' },
  ];

  return (
    <nav className="bg-white/80 backdrop-blur-sm border-b border-neutral-200/50 sticky top-0 z-50">
      <div className="max-w-7xl mx-auto px-4 sm:px-6">
        <div className="flex items-center justify-between h-16">
          <div className="flex items-center space-x-2">
            <div className="w-8 h-8 bg-sage rounded-xl flex items-center justify-center">
              <PenTool className="w-4 h-4 text-white" />
            </div>
            <span className="text-lg sm:text-xl font-semibold text-neutral-800">ContentFlow</span>
          </div>
          
          {/* Desktop Navigation */}
          <div className="hidden md:flex space-x-1">
            {navItems.map(({ path, icon: Icon, label }) => (
              <NavLink
                key={path}
                to={path}
                className={({ isActive }) =>
                  `flex items-center space-x-2 px-3 lg:px-4 py-2 rounded-xl text-sm font-medium transition-all duration-250 ${
                    isActive
                      ? 'bg-sage text-white shadow-sm'
                      : 'text-neutral-600 hover:text-sage hover:bg-sage/5'
                  }`
                }
              >
                <Icon className="w-4 h-4" />
                <span className="hidden lg:inline">{label}</span>
              </NavLink>
            ))}
          </div>
          
          {/* Mobile Menu Button */}
          <div className="md:hidden">
            <button
              onClick={() => setIsMobileMenuOpen(!isMobileMenuOpen)}
              className="p-2 rounded-xl text-neutral-600 hover:text-sage hover:bg-sage/5 transition-all duration-250"
            >
              <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                {isMobileMenuOpen ? (
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
                ) : (
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 6h16M4 12h16M4 18h16" />
                )}
              </svg>
            </button>
          </div>
        </div>
        
        {/* Mobile Navigation Menu */}
        {isMobileMenuOpen && (
          <div className="md:hidden border-t border-neutral-200/50 bg-white/95 backdrop-blur-sm">
            <div className="px-2 pt-2 pb-3 space-y-1">
              {navItems.map(({ path, icon: Icon, label }) => (
                <NavLink
                  key={path}
                  to={path}
                  onClick={() => setIsMobileMenuOpen(false)}
                  className={({ isActive }) =>
                    `flex items-center space-x-3 px-3 py-3 rounded-xl text-base font-medium transition-all duration-250 ${
                      isActive
                        ? 'bg-sage text-white shadow-sm'
                        : 'text-neutral-600 hover:text-sage hover:bg-sage/5'
                    }`
                  }
                >
                  <Icon className="w-5 h-5" />
                  <span>{label}</span>
                </NavLink>
              ))}
            </div>
          </div>
        )}
        </div>
    </nav>
  );
};

export default Navigation;
```

## File: project/src/pages/Analytics.tsx
```typescript
import React, { useState } from 'react';
import { TrendingUp, BarChart3, Calendar, Download } from 'lucide-react';
import MetricsOverview from '../components/analytics/MetricsOverview';
import ContentPerformance from '../components/analytics/ContentPerformance';
import ChannelAnalytics from '../components/analytics/ChannelAnalytics';
import PlanningInsights from '../components/analytics/PlanningInsights';

const Analytics = () => {
  const [timeRange, setTimeRange] = useState('30d');

  const timeRanges = [
    { value: '7d', label: 'Last 7 days' },
    { value: '30d', label: 'Last 30 days' },
    { value: '90d', label: 'Last 3 months' },
    { value: '1y', label: 'Last year' },
  ];

  const handleExport = () => {
    console.log('Exporting analytics data for:', timeRange);
    // Implement export functionality
    alert('Analytics data exported successfully!');
  };
  return (
    <div className="max-w-7xl mx-auto px-6 py-8">
      <div className="flex items-center justify-between mb-8">
        <div>
          <h1 className="text-3xl font-bold text-neutral-900 mb-2">Content Analytics</h1>
          <p className="text-neutral-600">Track performance and gain insights for better content planning</p>
        </div>
        
        <div className="flex items-center space-x-3">
          <select
            value={timeRange}
            onChange={(e) => setTimeRange(e.target.value)}
            className="px-4 py-2 border border-neutral-200 rounded-xl font-medium text-neutral-700 focus:ring-2 focus:ring-sage/20 focus:border-sage transition-all duration-200"
          >
            {timeRanges.map((range) => (
              <option key={range.value} value={range.value}>
                {range.label}
              </option>
            ))}
          </select>
          
          <button 
            onClick={handleExport}
            className="px-4 py-2 border border-neutral-200 rounded-xl font-medium text-neutral-700 hover:bg-neutral-50 transition-colors duration-200 flex items-center space-x-2"
          >
            <Download className="w-4 h-4" />
            <span>Export</span>
          </button>
        </div>
      </div>

      {/* Metrics Overview */}
      <MetricsOverview timeRange={timeRange} />

      {/* Main Analytics */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8 mt-8">
        <div className="lg:col-span-2 space-y-8">
          <ContentPerformance />
          <ChannelAnalytics />
        </div>
        
        <div>
          <PlanningInsights />
        </div>
      </div>
    </div>
  );
};

export default Analytics;
```

## File: project/src/pages/Calendar.tsx
```typescript
import React, { useState } from 'react';
import { ChevronLeft, ChevronRight, Plus, Grid3X3, List, Calendar as CalendarIcon, Filter, X } from 'lucide-react';
import { addMonths, subMonths, format } from 'date-fns';
import CalendarGrid from '../components/calendar/CalendarGrid';
import ContentCard from '../components/calendar/ContentCard';

const Calendar = () => {
  const [view, setView] = useState<'month' | 'week' | 'day'>('month');
  const [currentDate, setCurrentDate] = useState(new Date());
  const [showNewContentModal, setShowNewContentModal] = useState(false);
  const [selectedDate, setSelectedDate] = useState<Date | null>(null);
  const [newContentData, setNewContentData] = useState({
    title: '',
    description: '',
    type: 'blog',
    pillar: '',
    scheduledDate: '',
    scheduledTime: '09:00'
  });

  const viewButtons = [
    { key: 'month', label: 'Month', icon: Grid3X3 },
    { key: 'week', label: 'Week', icon: List },
    { key: 'day', label: 'Day', icon: CalendarIcon },
  ];

  const navigateMonth = (direction: 'prev' | 'next') => {
    setCurrentDate(prev => direction === 'next' ? addMonths(prev, 1) : subMonths(prev, 1));
  };

  const handleOpenNewContentModal = (date?: Date) => {
    if (date) {
      setSelectedDate(date);
      setNewContentData(prev => ({
        ...prev,
        scheduledDate: format(date, 'yyyy-MM-dd')
      }));
    } else {
      setSelectedDate(null);
      setNewContentData(prev => ({
        ...prev,
        scheduledDate: format(new Date(), 'yyyy-MM-dd')
      }));
    }
    setShowNewContentModal(true);
  };

  const handleCloseModal = () => {
    setShowNewContentModal(false);
    setSelectedDate(null);
    setNewContentData({
      title: '',
      description: '',
      type: 'blog',
      pillar: '',
      scheduledDate: '',
      scheduledTime: '09:00'
    });
  };

  const handleCreateContent = () => {
    if (!newContentData.title.trim()) {
      alert('Please enter a content title');
      return;
    }
    
    console.log('Creating content:', {
      ...newContentData,
      scheduledDateTime: `${newContentData.scheduledDate} ${newContentData.scheduledTime}`
    });
    
    // Here you would typically save to your state management or API
    alert('Content scheduled successfully!');
    handleCloseModal();
  };
  return (
    <>
      <div className="max-w-7xl mx-auto px-4 sm:px-6 py-6 sm:py-8">
      <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between mb-6 sm:mb-8 gap-4">
        <div>
          <h1 className="text-2xl sm:text-3xl font-bold text-neutral-900 mb-2">Editorial Calendar</h1>
          <p className="text-sm sm:text-base text-neutral-600">Plan, schedule, and organize your content strategy</p>
        </div>
        
        <div className="flex items-center space-x-2 sm:space-x-3 w-full sm:w-auto">
          <button className="px-3 sm:px-4 py-2 border border-neutral-200 rounded-xl font-medium text-neutral-700 hover:bg-neutral-50 transition-colors duration-200 flex items-center space-x-2 text-sm sm:text-base">
            <Filter className="w-4 h-4" />
            <span className="hidden sm:inline">Filter</span>
          </button>
          <button 
            onClick={() => handleOpenNewContentModal()}
            className="bg-sage text-white px-4 sm:px-6 py-2 sm:py-3 rounded-xl font-medium hover:bg-sage/90 transition-colors duration-200 flex items-center space-x-2 shadow-soft text-sm sm:text-base"
          >
            <Plus className="w-4 h-4" />
            <span className="hidden sm:inline">New Content</span>
            <span className="sm:hidden">New</span>
          </button>
        </div>
      </div>

      {/* Calendar Controls */}
      <div className="bg-white rounded-2xl p-4 sm:p-6 shadow-soft border border-neutral-100 mb-6">
        <div className="flex flex-col sm:flex-row items-center justify-between gap-4">
          <div className="flex items-center space-x-2 sm:space-x-4">
            <div className="flex items-center space-x-2">
              <button 
                onClick={() => navigateMonth('prev')}
                className="p-2 hover:bg-neutral-100 rounded-lg transition-colors duration-200"
              >
                <ChevronLeft className="w-5 h-5 text-neutral-600" />
              </button>
              <h2 className="text-lg sm:text-xl font-semibold text-neutral-900 min-w-[160px] sm:min-w-[200px] text-center">
                {format(currentDate, 'MMMM yyyy')}
              </h2>
              <button 
                onClick={() => navigateMonth('next')}
                className="p-2 hover:bg-neutral-100 rounded-lg transition-colors duration-200"
              >
                <ChevronRight className="w-5 h-5 text-neutral-600" />
              </button>
            </div>
          </div>

          <div className="flex bg-neutral-100 rounded-xl p-1">
            {viewButtons.map(({ key, label, icon: Icon }) => (
              <button
                key={key}
                onClick={() => setView(key as any)}
                className={`flex items-center space-x-1 sm:space-x-2 px-2 sm:px-4 py-2 rounded-lg text-xs sm:text-sm font-medium transition-all duration-200 ${
                  view === key
                    ? 'bg-white text-sage shadow-soft'
                    : 'text-neutral-600 hover:text-neutral-900'
                }`}
              >
                <Icon className="w-4 h-4" />
                <span className="hidden sm:inline">{label}</span>
              </button>
            ))}
          </div>
        </div>
      </div>

      {/* Calendar Grid */}
      <div className="bg-white rounded-2xl shadow-soft border border-neutral-100 overflow-hidden">
        <CalendarGrid 
          view={view} 
          currentDate={currentDate} 
          onDateClick={handleOpenNewContentModal}
        />
      </div>

      {/* Content Quick Add */}
      <div className="mt-6 sm:mt-8 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 sm:gap-6">
        <ContentCard
          title="Blog Post Draft"
          type="blog"
          status="draft"
          dueDate="Tomorrow"
          pillar="Thought Leadership"
        />
        <ContentCard
          title="Social Media Series"
          type="social"
          status="scheduled"
          dueDate="This week"
          pillar="Community Building"
        />
        <ContentCard
          title="Newsletter Template"
          type="email"
          status="review"
          dueDate="Friday"
          pillar="Product Education"
        />
      </div>
      </div>

      {/* New Content Modal */}
      {showNewContentModal && (
        <div className="fixed inset-0 bg-black/20 backdrop-blur-sm flex items-center justify-center z-50 p-4">
          <div className="bg-white rounded-2xl p-4 sm:p-6 w-full max-w-2xl shadow-xl border border-neutral-200 max-h-[90vh] overflow-y-auto">
            <div className="flex items-center justify-between mb-6">
              <div>
                <h2 className="text-lg sm:text-xl font-semibold text-neutral-900">Create New Content</h2>
                {selectedDate && (
                  <p className="text-xs sm:text-sm text-neutral-600 mt-1">
                    Scheduling for {format(selectedDate, 'EEEE, MMMM d, yyyy')}
                  </p>
                )}
              </div>
              <button
                onClick={handleCloseModal}
                className="p-2 hover:bg-neutral-100 rounded-lg transition-colors duration-200"
              >
                <X className="w-5 h-5 text-neutral-500" />
              </button>
            </div>
            
            <div className="space-y-4 sm:space-y-6">
              <input
                type="text"
                value={newContentData.title}
                onChange={(e) => setNewContentData(prev => ({ ...prev, title: e.target.value }))}
                placeholder="Content title..."
                className="w-full px-4 py-3 border border-neutral-200 rounded-xl focus:ring-2 focus:ring-sage/20 focus:border-sage transition-all duration-200"
                autoFocus
              />
              
              <textarea
                value={newContentData.description}
                onChange={(e) => setNewContentData(prev => ({ ...prev, description: e.target.value }))}
                placeholder="Content description..."
                rows={4}
                className="w-full px-4 py-3 border border-neutral-200 rounded-xl focus:ring-2 focus:ring-sage/20 focus:border-sage transition-all duration-200 resize-none"
              />
              
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div>
                  <label className="block text-sm font-medium text-neutral-700 mb-2">
                    Content Type
                  </label>
                  <select
                    value={newContentData.type}
                    onChange={(e) => setNewContentData(prev => ({ ...prev, type: e.target.value }))}
                    className="w-full px-4 py-3 border border-neutral-200 rounded-xl focus:ring-2 focus:ring-sage/20 focus:border-sage transition-all duration-200"
                  >
                    <option value="blog">Blog Post</option>
                    <option value="social">Social Media</option>
                    <option value="email">Email/Newsletter</option>
                    <option value="video">Video</option>
                    <option value="podcast">Podcast</option>
                  </select>
                </div>
                
                <div>
                  <label className="block text-sm font-medium text-neutral-700 mb-2">
                    Content Pillar
                  </label>
                  <select
                    value={newContentData.pillar}
                    onChange={(e) => setNewContentData(prev => ({ ...prev, pillar: e.target.value }))}
                    className="w-full px-4 py-3 border border-neutral-200 rounded-xl focus:ring-2 focus:ring-sage/20 focus:border-sage transition-all duration-200"
                  >
                    <option value="">Select pillar...</option>
                    <option value="Thought Leadership">Thought Leadership</option>
                    <option value="Product Education">Product Education</option>
                    <option value="Industry Insights">Industry Insights</option>
                    <option value="Community Building">Community Building</option>
                  </select>
                </div>
              </div>
              
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div>
                  <label className="block text-sm font-medium text-neutral-700 mb-2">
                    Scheduled Date
                  </label>
                  <input
                    type="date"
                    value={newContentData.scheduledDate}
                    onChange={(e) => setNewContentData(prev => ({ ...prev, scheduledDate: e.target.value }))}
                    className="w-full px-4 py-3 border border-neutral-200 rounded-xl focus:ring-2 focus:ring-sage/20 focus:border-sage transition-all duration-200"
                  />
                </div>
                
                <div>
                  <label className="block text-sm font-medium text-neutral-700 mb-2">
                    Scheduled Time
                  </label>
                  <input
                    type="time"
                    value={newContentData.scheduledTime}
                    onChange={(e) => setNewContentData(prev => ({ ...prev, scheduledTime: e.target.value }))}
                    className="w-full px-4 py-3 border border-neutral-200 rounded-xl focus:ring-2 focus:ring-sage/20 focus:border-sage transition-all duration-200"
                  />
                </div>
              </div>
              
              <div className="flex flex-col sm:flex-row items-center justify-end space-y-3 sm:space-y-0 sm:space-x-3 pt-4">
                <button
                  onClick={handleCloseModal}
                  className="w-full sm:w-auto px-6 py-3 border border-neutral-200 rounded-xl font-medium text-neutral-700 hover:bg-neutral-50 transition-colors duration-200"
                >
                  Cancel
                </button>
                <button
                  onClick={handleCreateContent}
                  className="w-full sm:w-auto bg-sage text-white px-6 py-3 rounded-xl font-medium hover:bg-sage/90 transition-colors duration-200"
                >
                  Schedule Content
                </button>
              </div>
            </div>
          </div>
        </div>
      )}
    </>
  );
};

export default Calendar;
```

## File: project/src/pages/Collaboration.tsx
```typescript
import React from 'react';
import { Users, MessageCircle, Clock, Plus } from 'lucide-react';
import TeamMembers from '../components/collaboration/TeamMembers';
import RecentCollaboration from '../components/collaboration/RecentCollaboration';
import SharedProjects from '../components/collaboration/SharedProjects';
import ActivityFeed from '../components/collaboration/ActivityFeed';

const Collaboration = () => {
  return (
    <div className="max-w-7xl mx-auto px-6 py-8">
      <div className="flex items-center justify-between mb-8">
        <div>
          <h1 className="text-3xl font-bold text-neutral-900 mb-2">Team Collaboration</h1>
          <p className="text-neutral-600">Work together on content strategy and execution</p>
        </div>
        
        <button className="bg-sage text-white px-6 py-3 rounded-xl font-medium hover:bg-sage/90 transition-colors duration-200 flex items-center space-x-2 shadow-soft">
          <Plus className="w-4 h-4" />
          <span>Invite Member</span>
        </button>
      </div>

      {/* Team Overview */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
        <div className="bg-white rounded-xl p-6 shadow-soft border border-neutral-100 text-center">
          <div className="w-12 h-12 bg-sage/10 rounded-xl flex items-center justify-center mx-auto mb-3">
            <Users className="w-6 h-6 text-sage" />
          </div>
          <div className="text-2xl font-bold text-neutral-900 mb-1">5</div>
          <div className="text-sm text-neutral-600">Team Members</div>
        </div>

        <div className="bg-white rounded-xl p-6 shadow-soft border border-neutral-100 text-center">
          <div className="w-12 h-12 bg-blue-500/10 rounded-xl flex items-center justify-center mx-auto mb-3">
            <MessageCircle className="w-6 h-6 text-blue-500" />
          </div>
          <div className="text-2xl font-bold text-neutral-900 mb-1">23</div>
          <div className="text-sm text-neutral-600">Active Discussions</div>
        </div>

        <div className="bg-white rounded-xl p-6 shadow-soft border border-neutral-100 text-center">
          <div className="w-12 h-12 bg-purple-500/10 rounded-xl flex items-center justify-center mx-auto mb-3">
            <Clock className="w-6 h-6 text-purple-500" />
          </div>
          <div className="text-2xl font-bold text-neutral-900 mb-1">12</div>
          <div className="text-sm text-neutral-600">Pending Reviews</div>
        </div>
      </div>

      {/* Main Content */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <div className="lg:col-span-2 space-y-8">
          <SharedProjects />
          <RecentCollaboration />
        </div>
        
        <div className="space-y-8">
          <TeamMembers />
          <ActivityFeed />
        </div>
      </div>
    </div>
  );
};

export default Collaboration;
```

## File: project/src/pages/Dashboard.tsx
```typescript
import React from 'react';
import { Calendar, Lightbulb, Target, TrendingUp, Clock, Users } from 'lucide-react';
import QuickActions from '../components/dashboard/QuickActions';
import RecentActivity from '../components/dashboard/RecentActivity';
import ContentPillars from '../components/dashboard/ContentPillars';
import UpcomingDeadlines from '../components/dashboard/UpcomingDeadlines';

const Dashboard = () => {
  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 py-6 sm:py-8">
      <div className="mb-8">
        <h1 className="text-2xl sm:text-3xl font-bold text-neutral-900 mb-2">Good morning, Sarah</h1>
        <p className="text-sm sm:text-base text-neutral-600">Let's make today's content planning productive and strategic.</p>
      </div>

      {/* Stats Overview */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4 sm:gap-6 mb-8">
        <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100 hover:shadow-medium transition-shadow duration-250">
          <div className="flex items-center justify-between mb-3">
            <div className="w-10 h-10 bg-sage/10 rounded-xl flex items-center justify-center">
              <Calendar className="w-5 h-5 text-sage" />
            </div>
            <span className="text-2xl font-bold text-neutral-900">23</span>
          </div>
          <h3 className="text-xs sm:text-sm font-medium text-neutral-600">Content Planned</h3>
          <p className="text-xs text-neutral-500 mt-1 hidden sm:block">This month</p>
        </div>

        <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100 hover:shadow-medium transition-shadow duration-250">
          <div className="flex items-center justify-between mb-3">
            <div className="w-10 h-10 bg-warm-blue/10 rounded-xl flex items-center justify-center">
              <Lightbulb className="w-5 h-5 text-warm-blue" />
            </div>
            <span className="text-2xl font-bold text-neutral-900">47</span>
          </div>
          <h3 className="text-xs sm:text-sm font-medium text-neutral-600">Ideas Captured</h3>
          <p className="text-xs text-neutral-500 mt-1 hidden sm:block">Ready to develop</p>
        </div>

        <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100 hover:shadow-medium transition-shadow duration-250">
          <div className="flex items-center justify-between mb-3">
            <div className="w-10 h-10 bg-warm-amber/10 rounded-xl flex items-center justify-center">
              <Target className="w-5 h-5 text-warm-amber" />
            </div>
            <span className="text-2xl font-bold text-neutral-900">89%</span>
          </div>
          <h3 className="text-xs sm:text-sm font-medium text-neutral-600">Goal Progress</h3>
          <p className="text-xs text-neutral-500 mt-1 hidden sm:block">Content strategy</p>
        </div>

        <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100 hover:shadow-medium transition-shadow duration-250">
          <div className="flex items-center justify-between mb-3">
            <div className="w-10 h-10 bg-soft-emerald/10 rounded-xl flex items-center justify-center">
              <TrendingUp className="w-5 h-5 text-soft-emerald" />
            </div>
            <span className="text-2xl font-bold text-neutral-900">+12%</span>
          </div>
          <h3 className="text-xs sm:text-sm font-medium text-neutral-600">Engagement</h3>
          <p className="text-xs text-neutral-500 mt-1 hidden sm:block">vs last month</p>
        </div>
      </div>

      {/* Main Content Grid */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 lg:gap-8">
        <div className="lg:col-span-2 space-y-8">
          <QuickActions />
          <ContentPillars />
        </div>
        
        <div className="space-y-6 lg:space-y-8">
          <UpcomingDeadlines />
          <RecentActivity />
        </div>
      </div>
    </div>
  );
};

export default Dashboard;
```

## File: project/src/pages/Ideation.tsx
```typescript
import React, { useState } from 'react';
import { Plus, Lightbulb, Tag, Filter } from 'lucide-react';
import IdeaBoard from '../components/ideation/IdeaBoard';
import IdeaCapture from '../components/ideation/IdeaCapture';
import TopicClusters from '../components/ideation/TopicClusters';

const Ideation = () => {
  const [showCapture, setShowCapture] = useState(false);

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 py-6 sm:py-8">
      <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between mb-6 sm:mb-8 gap-4">
        <div>
          <h1 className="text-2xl sm:text-3xl font-bold text-neutral-900 mb-2">Content Ideation</h1>
          <p className="text-sm sm:text-base text-neutral-600">Capture, organize, and develop your content ideas</p>
        </div>
        
        <div className="flex items-center space-x-2 sm:space-x-3 w-full sm:w-auto">
          <button className="px-3 sm:px-4 py-2 border border-neutral-200 rounded-xl font-medium text-neutral-700 hover:bg-neutral-50 transition-colors duration-200 flex items-center space-x-2 text-sm sm:text-base">
            <Filter className="w-4 h-4" />
            <span className="hidden sm:inline">Filter</span>
          </button>
          <button 
            onClick={() => setShowCapture(true)}
            className="bg-sage text-white px-4 sm:px-6 py-2 sm:py-3 rounded-xl font-medium hover:bg-sage/90 transition-colors duration-200 flex items-center space-x-2 shadow-soft text-sm sm:text-base"
          >
            <Plus className="w-4 h-4" />
            <span className="hidden sm:inline">New Idea</span>
            <span className="sm:hidden">New</span>
          </button>
        </div>
      </div>

      {/* Quick Stats */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4 sm:gap-6 mb-6 sm:mb-8">
        <div className="bg-white rounded-xl p-3 sm:p-4 shadow-soft border border-neutral-100">
          <div className="flex items-center space-x-3">
            <div className="w-8 h-8 sm:w-10 sm:h-10 bg-sage/10 rounded-xl flex items-center justify-center">
              <Lightbulb className="w-5 h-5 text-sage" />
            </div>
            <div>
              <div className="text-xl sm:text-2xl font-bold text-neutral-900">47</div>
              <div className="text-xs sm:text-sm text-neutral-600">Total Ideas</div>
            </div>
          </div>
        </div>

        <div className="bg-white rounded-xl p-3 sm:p-4 shadow-soft border border-neutral-100">
          <div className="flex items-center space-x-3">
            <div className="w-8 h-8 sm:w-10 sm:h-10 bg-warm-blue/10 rounded-xl flex items-center justify-center">
              <Tag className="w-5 h-5 text-warm-blue" />
            </div>
            <div>
              <div className="text-xl sm:text-2xl font-bold text-neutral-900">12</div>
              <div className="text-xs sm:text-sm text-neutral-600">Categories</div>
            </div>
          </div>
        </div>

        <div className="bg-white rounded-xl p-3 sm:p-4 shadow-soft border border-neutral-100">
          <div className="flex items-center space-x-3">
            <div className="w-8 h-8 sm:w-10 sm:h-10 bg-dusty-purple/10 rounded-xl flex items-center justify-center">
              <Lightbulb className="w-5 h-5 text-dusty-purple" />
            </div>
            <div>
              <div className="text-xl sm:text-2xl font-bold text-neutral-900">23</div>
              <div className="text-xs sm:text-sm text-neutral-600">In Development</div>
            </div>
          </div>
        </div>

        <div className="bg-white rounded-xl p-3 sm:p-4 shadow-soft border border-neutral-100">
          <div className="flex items-center space-x-3">
            <div className="w-8 h-8 sm:w-10 sm:h-10 bg-soft-emerald/10 rounded-xl flex items-center justify-center">
              <Lightbulb className="w-5 h-5 text-soft-emerald" />
            </div>
            <div>
              <div className="text-xl sm:text-2xl font-bold text-neutral-900">8</div>
              <div className="text-xs sm:text-sm text-neutral-600">Ready to Publish</div>
            </div>
          </div>
        </div>
      </div>

      {/* Main Content */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6 lg:gap-8">
        <div className="lg:col-span-2">
          <IdeaBoard />
        </div>
        <div className="mt-6 lg:mt-0">
          <TopicClusters />
        </div>
      </div>

      {/* Idea Capture Modal */}
      {showCapture && (
        <IdeaCapture onClose={() => setShowCapture(false)} />
      )}
    </div>
  );
};

export default Ideation;
```

## File: project/src/pages/Library.tsx
```typescript
import React, { useState } from 'react';
import { Search, Filter, Grid3X3, List, Plus, FolderOpen } from 'lucide-react';
import AssetGrid from '../components/library/AssetGrid';
import AssetList from '../components/library/AssetList';
import FolderTree from '../components/library/FolderTree';

const Library = () => {
  const [view, setView] = useState<'grid' | 'list'>('grid');
  const [searchTerm, setSearchTerm] = useState('');

  return (
    <div className="max-w-7xl mx-auto px-6 py-8">
      <div className="flex items-center justify-between mb-8">
        <div>
          <h1 className="text-3xl font-bold text-neutral-900 mb-2">Content Library</h1>
          <p className="text-neutral-600">Organize and manage your content assets, templates, and resources</p>
        </div>
        
        <button className="bg-sage text-white px-6 py-3 rounded-xl font-medium hover:bg-sage/90 transition-colors duration-200 flex items-center space-x-2 shadow-soft">
          <Plus className="w-4 h-4" />
          <span>Add Content</span>
        </button>
      </div>

      {/* Search and Filters */}
      <div className="bg-white rounded-2xl p-6 shadow-soft border border-neutral-100 mb-6">
        <div className="flex items-center justify-between">
          <div className="flex items-center space-x-4 flex-1">
            <div className="relative flex-1 max-w-md">
              <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-neutral-400 w-4 h-4" />
              <input
                type="text"
                value={searchTerm}
                onChange={(e) => setSearchTerm(e.target.value)}
                placeholder="Search content, templates, and assets..."
                className="w-full pl-10 pr-4 py-3 border border-neutral-200 rounded-xl focus:ring-2 focus:ring-sage/20 focus:border-sage transition-all duration-200"
              />
            </div>
            
            <button className="px-4 py-3 border border-neutral-200 rounded-xl font-medium text-neutral-700 hover:bg-neutral-50 transition-colors duration-200 flex items-center space-x-2">
              <Filter className="w-4 h-4" />
              <span>Filters</span>
            </button>
          </div>

          <div className="flex bg-neutral-100 rounded-xl p-1 ml-4">
            <button
              onClick={() => setView('grid')}
              className={`p-2 rounded-lg transition-all duration-200 ${
                view === 'grid' ? 'bg-white shadow-soft' : 'hover:bg-neutral-200'
              }`}
            >
              <Grid3X3 className="w-4 h-4 text-neutral-600" />
            </button>
            <button
              onClick={() => setView('list')}
              className={`p-2 rounded-lg transition-all duration-200 ${
                view === 'list' ? 'bg-white shadow-soft' : 'hover:bg-neutral-200'
              }`}
            >
              <List className="w-4 h-4 text-neutral-600" />
            </button>
          </div>
        </div>
      </div>

      {/* Content */}
      <div className="grid grid-cols-1 lg:grid-cols-4 gap-8">
        <div className="lg:col-span-1">
          <FolderTree />
        </div>
        
        <div className="lg:col-span-3">
          {view === 'grid' ? <AssetGrid /> : <AssetList />}
        </div>
      </div>
    </div>
  );
};

export default Library;
```

## File: project/src/pages/Strategy.tsx
```typescript
import React from 'react';
import { Target, FileText, TrendingUp, Users } from 'lucide-react';
import ContentPillarsStrategy from '../components/strategy/ContentPillarsStrategy';
import ContentBriefs from '../components/strategy/ContentBriefs';
import StrategicGoals from '../components/strategy/StrategicGoals';

const Strategy = () => {
  return (
    <div className="max-w-7xl mx-auto px-6 py-8">
      <div className="mb-8">
        <h1 className="text-3xl font-bold text-neutral-900 mb-2">Content Strategy</h1>
        <p className="text-neutral-600">Define your strategic approach and create comprehensive content plans</p>
      </div>

      {/* Strategy Overview */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
        <div className="bg-white rounded-xl p-6 shadow-soft border border-neutral-100 text-center">
          <div className="w-12 h-12 bg-sage/10 rounded-xl flex items-center justify-center mx-auto mb-3">
            <Target className="w-6 h-6 text-sage" />
          </div>
          <div className="text-2xl font-bold text-neutral-900 mb-1">4</div>
          <div className="text-sm text-neutral-600">Content Pillars</div>
        </div>

        <div className="bg-white rounded-xl p-6 shadow-soft border border-neutral-100 text-center">
          <div className="w-12 h-12 bg-blue-500/10 rounded-xl flex items-center justify-center mx-auto mb-3">
            <FileText className="w-6 h-6 text-warm-blue" />
          </div>
          <div className="text-2xl font-bold text-neutral-900 mb-1">12</div>
          <div className="text-sm text-neutral-600">Active Briefs</div>
        </div>

        <div className="bg-white rounded-xl p-6 shadow-soft border border-neutral-100 text-center">
          <div className="w-12 h-12 bg-dusty-purple/10 rounded-xl flex items-center justify-center mx-auto mb-3">
            <TrendingUp className="w-6 h-6 text-dusty-purple" />
          </div>
          <div className="text-2xl font-bold text-neutral-900 mb-1">89%</div>
          <div className="text-sm text-neutral-600">Goal Progress</div>
        </div>

        <div className="bg-white rounded-xl p-6 shadow-soft border border-neutral-100 text-center">
          <div className="w-12 h-12 bg-warm-amber/10 rounded-xl flex items-center justify-center mx-auto mb-3">
            <Users className="w-6 h-6 text-warm-amber" />
          </div>
          <div className="text-2xl font-bold text-neutral-900 mb-1">5</div>
          <div className="text-sm text-neutral-600">Team Members</div>
        </div>
      </div>

      {/* Main Content */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        <div className="lg:col-span-2 space-y-8">
          <ContentBriefs />
          <ContentPillarsStrategy />
        </div>
        
        <div>
          <StrategicGoals />
        </div>
      </div>
    </div>
  );
};

export default Strategy;
```

## File: project/src/App.tsx
```typescript
import React from 'react';
import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import { DndProvider } from 'react-dnd';
import { HTML5Backend } from 'react-dnd-html5-backend';
import Navigation from './components/Navigation';
import Dashboard from './pages/Dashboard';
import Calendar from './pages/Calendar';
import Ideation from './pages/Ideation';
import Strategy from './pages/Strategy';
import Library from './pages/Library';
import Analytics from './pages/Analytics';
import Collaboration from './pages/Collaboration';

function App() {
  return (
    <DndProvider backend={HTML5Backend}>
      <Router>
        <div className="min-h-screen bg-cream">
          <Navigation />
          <main className="transition-all duration-300 ease-in-out">
            <Routes>
              <Route path="/" element={<Dashboard />} />
              <Route path="/calendar" element={<Calendar />} />
              <Route path="/ideation" element={<Ideation />} />
              <Route path="/strategy" element={<Strategy />} />
              <Route path="/library" element={<Library />} />
              <Route path="/analytics" element={<Analytics />} />
              <Route path="/collaboration" element={<Collaboration />} />
            </Routes>
          </main>
        </div>
      </Router>
    </DndProvider>
  );
}

export default App;
```

## File: project/src/index.css
```css
@tailwind base;
@tailwind components;
@tailwind utilities;
```

## File: project/src/main.tsx
```typescript
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import App from './App.tsx';
import './index.css';

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>
);
```

## File: project/src/vite-env.d.ts
```typescript
/// <reference types="vite/client" />
```

## File: project/.gitignore
```
# Logs
logs
*.log
npm-debug.log*
yarn-debug.log*
yarn-error.log*
pnpm-debug.log*
lerna-debug.log*

node_modules
dist
dist-ssr
*.local

# Editor directories and files
.vscode/*
!.vscode/extensions.json
.idea
.DS_Store
*.suo
*.ntvs*
*.njsproj
*.sln
*.sw?
.env
```

## File: project/eslint.config.js
```javascript
import js from '@eslint/js';
import globals from 'globals';
import reactHooks from 'eslint-plugin-react-hooks';
import reactRefresh from 'eslint-plugin-react-refresh';
import tseslint from 'typescript-eslint';

export default tseslint.config(
  { ignores: ['dist'] },
  {
    extends: [js.configs.recommended, ...tseslint.configs.recommended],
    files: ['**/*.{ts,tsx}'],
    languageOptions: {
      ecmaVersion: 2020,
      globals: globals.browser,
    },
    plugins: {
      'react-hooks': reactHooks,
      'react-refresh': reactRefresh,
    },
    rules: {
      ...reactHooks.configs.recommended.rules,
      'react-refresh/only-export-components': [
        'warn',
        { allowConstantExport: true },
      ],
    },
  }
);
```

## File: project/index.html
```html
<!doctype html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <link rel="icon" type="image/svg+xml" href="/vite.svg" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>Modern Content Planning Platform</title>
  </head>
  <body>
    <div id="root"></div>
    <script type="module" src="/src/main.tsx"></script>
  </body>
</html>
```

## File: project/package.json
```json
{
  "name": "vite-react-typescript-starter",
  "private": true,
  "version": "0.0.0",
  "type": "module",
  "scripts": {
    "dev": "vite",
    "build": "vite build",
    "lint": "eslint .",
    "preview": "vite preview"
  },
  "dependencies": {
    "@types/react-router-dom": "^5.3.3",
    "date-fns": "^4.1.0",
    "lucide-react": "^0.344.0",
    "react": "^18.3.1",
    "react-dnd": "^16.0.1",
    "react-dnd-html5-backend": "^16.0.1",
    "react-dom": "^18.3.1",
    "react-router-dom": "^7.7.0"
  },
  "devDependencies": {
    "@eslint/js": "^9.9.1",
    "@types/react": "^18.3.5",
    "@types/react-dom": "^18.3.0",
    "@vitejs/plugin-react": "^4.3.1",
    "autoprefixer": "^10.4.18",
    "eslint": "^9.9.1",
    "eslint-plugin-react-hooks": "^5.1.0-rc.0",
    "eslint-plugin-react-refresh": "^0.4.11",
    "globals": "^15.9.0",
    "postcss": "^8.4.35",
    "tailwindcss": "^3.4.1",
    "typescript": "^5.5.3",
    "typescript-eslint": "^8.3.0",
    "vite": "^5.4.2"
  }
}
```

## File: project/postcss.config.js
```javascript
export default {
  plugins: {
    tailwindcss: {},
    autoprefixer: {},
  },
};
```

## File: project/tailwind.config.js
```javascript
/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  theme: {
    extend: {
      colors: {
        sage: '#497552',
        cream: '#faf9f7',
        'warm-blue': '#6B8CAE',
        'dusty-purple': '#8B7BA8',
        'warm-amber': '#C4956C',
        'muted-rose': '#B8868B',
        'soft-emerald': '#7BA05B',
        'warm-neutral': '#9B9B9B',
      },
      fontFamily: {
        sans: [
          '-apple-system',
          'BlinkMacSystemFont', 
          'Segoe UI',
          'Roboto',
          'Oxygen',
          'Ubuntu',
          'Cantarell',
          'sans-serif'
        ],
      },
      boxShadow: {
        'soft': '0 2px 8px -2px rgba(0, 0, 0, 0.08)',
        'medium': '0 4px 16px -4px rgba(0, 0, 0, 0.12)',
      },
      borderRadius: {
        'xl': '12px',
        '2xl': '16px',
      },
      transitionDuration: {
        '250': '250ms',
      },
      lineHeight: {
        'relaxed': '1.6',
      },
      spacing: {
        '18': '4.5rem',
      },
    },
  },
  plugins: [],
};
```

## File: project/tsconfig.app.json
```json
{
  "compilerOptions": {
    "target": "ES2020",
    "useDefineForClassFields": true,
    "lib": ["ES2020", "DOM", "DOM.Iterable"],
    "module": "ESNext",
    "skipLibCheck": true,

    /* Bundler mode */
    "moduleResolution": "bundler",
    "allowImportingTsExtensions": true,
    "isolatedModules": true,
    "moduleDetection": "force",
    "noEmit": true,
    "jsx": "react-jsx",

    /* Linting */
    "strict": true,
    "noUnusedLocals": true,
    "noUnusedParameters": true,
    "noFallthroughCasesInSwitch": true
  },
  "include": ["src"]
}
```

## File: project/tsconfig.json
```json
{
  "files": [],
  "references": [
    { "path": "./tsconfig.app.json" },
    { "path": "./tsconfig.node.json" }
  ]
}
```

## File: project/tsconfig.node.json
```json
{
  "compilerOptions": {
    "target": "ES2022",
    "lib": ["ES2023"],
    "module": "ESNext",
    "skipLibCheck": true,

    /* Bundler mode */
    "moduleResolution": "bundler",
    "allowImportingTsExtensions": true,
    "isolatedModules": true,
    "moduleDetection": "force",
    "noEmit": true,

    /* Linting */
    "strict": true,
    "noUnusedLocals": true,
    "noUnusedParameters": true,
    "noFallthroughCasesInSwitch": true
  },
  "include": ["vite.config.ts"]
}
```

## File: project/vite.config.ts
```typescript
import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [react()],
  optimizeDeps: {
    exclude: ['lucide-react'],
  },
});
```
